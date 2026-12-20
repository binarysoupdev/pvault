package app

import (
	"pvault/app/flags"

	"github.com/binarysoupdev/go-commando/command"
)

type SearchCommand struct {
	command.CommandBase
	command.FlagCommand

	vault  flags.VaultFlags
	search flags.SearchFlags
	conn   flags.ConnFlags
}

func NewSearchCommand() *SearchCommand {
	return &SearchCommand{
		CommandBase: command.NewCommandBase("search", "Search records in the vault"),
	}
}

func (cmd *SearchCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)
	cmd.search = flags.NewSearchFlags(cmd.Flags)
	cmd.conn = flags.NewConnFlags(cmd.Flags, cmd.vault)

	return nil
}

func (cmd SearchCommand) Run(args []string) error {
	cmd.ParseFlags(args)

	v, err := cmd.conn.OpenLocalOrRemote()
	if err != nil {
		return err
	}
	defer v.Close()

	return cmd.search.Display(v)
}
