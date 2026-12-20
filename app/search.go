package app

import (
	"pvault/app/config"
	"pvault/app/flags"
	config_flow "pvault/app/flow/config"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/json"
)

type SearchCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]

	search flags.SearchFlag
	conn   flags.ConnFlag
}

func NewSearchCommand(configLoader json.Loader[config.Config]) *SearchCommand {
	return &SearchCommand{
		CommandBase:   command.NewCommandBase("search", "Search records in the vault"),
		ConfigCommand: command.NewConfigCommand(configLoader),
	}
}

func (cmd *SearchCommand) Initialize() error {
	err := config_flow.LoadConfig(&cmd.ConfigCommand)
	if err != nil {
		return err
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.search = flags.NewSearchFlag(cmd.Flags)
	cmd.conn = flags.NewConnFlag(cmd.Flags, cmd.Config.VaultPath)

	return nil
}

func (cmd SearchCommand) Run(args []string) error {
	cmd.ParseFlags(args)

	v, err := cmd.conn.ConnectToVault()
	if err != nil {
		return err
	}
	defer v.Close()

	return cmd.search.Display(v)
}
