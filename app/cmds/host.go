package cmds

import (
	"bytes"
	"crypto/rand"
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	"pvault/app/flow/prompt"
	vault_flow "pvault/app/flow/vault"
	"pvault/net"
	"pvault/vault"

	"github.com/binarysoupdev/cryptool/crypt"
	crypt_net "github.com/binarysoupdev/cryptool/net"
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

	s, err := crypt_net.StartServer(*port)
	if err != nil {
		return errors.Chain(err, "error starting server")
	}
	defer s.Close()

	style.BoldInfo.Printf("Listening at: %s\n", s.Addr())

	s.Listen(func(_ int, c *crypt_net.Conn) {
		if err := cmd.handle(c, v, password); err != nil {
			style.Error.Printf("[x] %s\n", err)
		}
	}, 1)

	return nil
}

func (cmd HostCommand) handle(c *crypt_net.Conn, v vault.Vault, password string) error {
	style.Create.Printf("[+] Connected to Client: %s\n", c.RemoteAddr().String())

	if err := cmd.encryptConnection(c, password); err != nil {
		return errors.Chain(err, "error encrypting connection")
	}
	style.Create.Println("[+] client authenticated")

	for {
		if err := v.HandleRequest(c); err != nil {
			return err
		}
	}
}

func (cmd HostCommand) encryptConnection(c *crypt_net.Conn, password string) error {
	crypt, salt := crypt.NewFromPassword(password)

	if err := c.WriteMessage(salt); err != nil {
		return errors.Chain(err, "error writing salt")
	}

	const CHALLENGE_SIZE = 256
	challenge := make([]byte, CHALLENGE_SIZE)
	rand.Read(challenge)

	if err := c.WriteMessage(challenge); err != nil {
		return errors.Chain(err, "error writing challenge")
	}

	if err := cmd.validateChallenge(c, crypt, challenge); err != nil {
		net.WriteErrorResponse(c, err)
		return err
	}

	if err := net.WriteResponseOK(c); err != nil {
		return err
	}

	c.SetEncryption(crypt)
	return nil
}

func (cmd HostCommand) validateChallenge(c *crypt_net.Conn, crypt crypt.Crypt, challenge []byte) error {
	res, err := c.ReadMessage()
	if err != nil {
		return errors.Chain(err, "error reading challenge message")
	}

	plaintext, err := crypt.Decrypt(res)
	if err != nil {
		return errors.Chain(err, "error decrypting challenge")
	}

	if !bytes.Equal(plaintext, challenge) {
		return errors.New("challenges do not match")
	}

	return nil
}
