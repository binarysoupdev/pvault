package app

import (
	"fmt"
	"log"
	"net"
	"pvault/app/flags"
	"pvault/app/util"
	"pvault/vault/conn"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type HostCommand struct {
	command.CommandBase
	command.FlagCommand

	vault flags.VaultFlags
}

func NewHostCommand() *HostCommand {
	return &HostCommand{
		CommandBase: command.NewCommandBase("host", "Run the vault as a host"),
	}
}

func (cmd *HostCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)

	return nil
}

func (cmd HostCommand) Run(args []string) error {
	port := cmd.Flags.String("port", "8080", "the port to run on")
	cmd.Flags.Parse(args)

	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}

	password := util.PromptPassword("Enter PASSWORD: ")
	if util.PromptPassword("Verify PASSWORD: ") != password {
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
		defer c.Close()

		log.Println(style.Create.Sprintf("[+] Accepted Client: %s", c.RemoteAddr().String()))
		v.Log.Printf("[+] connected to client: %s\n", c.RemoteAddr().String())

		crypt, err := crypt.EncryptHostConn(c, func() string { return password })
		if err != nil {
			v.Log.Printf("[x] authentication failed: %s\n", err)
			cmd.logError(fmt.Errorf("error encrypting connection: %s", err))
			continue
		}

		if err := conn.NewHost(v).Handle(crypt); err != nil {
			cmd.logError(err)
			continue
		}

		log.Println(style.Delete.Sprint("[=] Connection Ended"))
		v.Log.Printf("[x] lost client: %s\n", c.RemoteAddr().String())
	}
}

func (cmd HostCommand) logError(err error) {
	log.Println(style.Error.Sprintf("[x] %s", err))
}
