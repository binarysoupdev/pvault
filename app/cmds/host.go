package cmds

import (
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	"pvault/app/flow/prompt"
	vault_flow "pvault/app/flow/vault"

	"github.com/binarysoupdev/cryptool/net"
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

	h, err := net.StartSecureHost(*port, password)
	if err != nil {
		return errors.ChainFormat(err, "error starting host on port %s", *port)
	}
	defer h.Close()

	style.BoldInfo.Printf("Listening at: %s\n", h.Addr())

	h.Listen(1,
		func(_ int, c net.Conn) {
			style.Create.Printf("[+] Connected to Client: %s\n", c.RemoteAddr().String())

			for {
				if err := v.HandleRequest(c); err != nil {
					style.Error.Printf("[x] %s\n", err)
					break
				}
			}
		},
		func(err error) {
			style.Error.Printf("[x] error accepting new client\n  %s\n", err)
		})

	return nil
}
