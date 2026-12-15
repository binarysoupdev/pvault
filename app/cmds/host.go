package cmds

import (
	"bytes"
	"crypto/rand"
	std_json "encoding/json"
	"io"
	"net"
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	"pvault/app/flow/prompt"
	vault_flow "pvault/app/flow/vault"
	"pvault/vault"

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
		c, err := ln.Accept()
		if err != nil {
			return errors.Chain(err, "error accepting new client")
		}
		style.Create.Printf("[+] Connected to Client: %s\n", c.RemoteAddr().String())

		if err := cmd.handle(c, v, password); err != nil {
			style.Error.Printf("[x] %s\n", err)
			cmd.sendErrorResponse(c, err)
		}
	}
}

func (cmd HostCommand) handle(c net.Conn, v vault.Vault, password string) error {
	var err error

	c, err = cmd.encryptConnection(c, password)
	if err != nil {
		return err
	}

	for {
		route := []byte{0}
		if _, err := c.Read(route); err != nil {
			return errors.New("connection terminated")
		}

		if err := cmd.router(v, route[0], c, c); err != nil {
			return err
		}
	}
}

func (cmd HostCommand) router(v vault.Vault, route byte, req io.Reader, res io.Writer) error {
	switch route {
	case vault.REQUEST_SEARCH:
		style.Info.Println("[=] received search request")
		return v.HandleSearchRequest(req, res)
	case vault.REQUEST_LOAD_RECORD:
		style.Info.Println("[=] received load record request")
		return v.HandleLoadRecordRequest(req, res)
	default:
		return errors.Format("invalid request %d", route)
	}
}

func (cmd HostCommand) sendErrorResponse(res io.Writer, err error) error {
	type Error struct {
		Msg string `json:"msg"`
	}

	if _, err := res.Write([]byte{1}); err != nil {
		return err
	}
	return std_json.NewEncoder(res).Encode(
		Error{Msg: err.Error()},
	)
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
		return nil, errors.Chain(err, "error encrypting connection")
	}

	if _, err := c.Write([]byte{0}); err != nil {
		return nil, err
	}
	return crypt.NewConn(c), nil
}

func (cmd HostCommand) validateChallenge(c net.Conn, crypt crypt.Crypt, challenge []byte) error {
	const ENCRYPTED_CHALLENGE_SIZE = 284

	ciphertext := make([]byte, ENCRYPTED_CHALLENGE_SIZE)
	if _, err := c.Read(ciphertext); err != nil {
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
