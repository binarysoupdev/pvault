package cmds

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"net"
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	"pvault/app/flow/prompt"
	vault_flow "pvault/app/flow/vault"
	"pvault/vault/remote"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
	"github.com/binarysoupdev/got-style/style"
)

type HostCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]
}

func NewHostCommand(configLoader json.Loader[config.Config]) *HostCommand {
	return &HostCommand{
		CommandBase:   command.NewCommandBase("host", "run the vault as a host"),
		ConfigCommand: command.NewConfigCommand(configLoader),
	}
}

func (cmd *HostCommand) Initialize() error {
	err := config_flow.LoadConfig(&cmd.ConfigCommand)
	if err != nil {
		return err
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
	return nil
}

func (cmd HostCommand) Run(args []string) error {
	port := cmd.Flags.String("port", "8080", "the port to run on")
	cmd.Flags.Parse(args)

	v, err := vault_flow.OpenCurrentVault(cmd.Config.VaultPath)
	if err != nil {
		return err
	}

	password := prompt.Password("Enter PASSWORD: ")
	if prompt.Password("Verify PASSWORD: ") != password {
		return errors.New("passwords do not match")
	}

	ln, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		return errors.ChainFormat(err, "error starting host on port %s", *port)
	}
	defer ln.Close()
	style.BoldInfo.Printf("Listening at: %s\n", ln.Addr())

	for {
		conn, err := ln.Accept()
		if err != nil {
			return errors.Chain(err, "error accepting new client")
		}

		log.Println(style.Create.Sprintf("[+] Accepted Client: %s", conn.RemoteAddr().String()))
		v.Log.Printf("[+] connected to client: %s\n", conn.RemoteAddr().String())

		conn, err = cmd.encryptConnection(conn, password)
		if err != nil {
			v.Log.Printf("[x] authentication failed: %s\n", err)
			cmd.logError(fmt.Errorf("error encrypting connection: %s", err))
			continue
		}

		if err := remote.NewHost(v).Handle(conn); err != nil {
			cmd.logError(err)
			continue
		}

		log.Println(style.Delete.Sprint("[=] Connection Ended"))
		v.Log.Printf("[x] lost client: %s\n", conn.RemoteAddr().String())
	}
}

func (cmd HostCommand) logError(err error) {
	log.Println(style.Error.Sprintf("[x] %s", err))
}

func (cmd HostCommand) encryptConnection(c net.Conn, password string) (net.Conn, error) {
	const CHALLENGE_SIZE = 256
	crypt, salt := crypt.NewFromPassword(password)

	if _, err := c.Write(salt); err != nil {
		return nil, err
	}

	challenge := make([]byte, CHALLENGE_SIZE)
	rand.Read(challenge)

	if _, err := c.Write(challenge); err != nil {
		return nil, err
	}

	if err := cmd.validateChallenge(c, crypt, challenge); err != nil {
		c.Write([]byte{1}) // FAIL
		return nil, err
	}

	if _, err := c.Write([]byte{0}); err != nil { // SUCCESS
		return nil, err
	}
	return crypt.NewConn(c), nil
}

func (cmd HostCommand) validateChallenge(c net.Conn, crypt crypt.Crypt, challenge []byte) error {
	const ENCRYPTED_CHALLENGE_SIZE = 284

	ciphertext := make([]byte, ENCRYPTED_CHALLENGE_SIZE)
	if _, err := io.ReadFull(c, ciphertext); err != nil {
		return err
	}

	plaintext, err := crypt.Decrypt(ciphertext)
	if err != nil {
		return err
	}

	if !bytes.Equal(plaintext, challenge) {
		return errors.New("challenge does not match")
	}
	return nil
}
