package app

import (
	"pvault/app/flags"
	"pvault/app/util"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
	"github.com/google/uuid"
)

type DeleteCommand struct {
	command.CommandBase
	command.FlagCommand

	vault  flags.VaultFlags
	search flags.SearchFlags
}

func NewDeleteCommand() *DeleteCommand {
	return &DeleteCommand{
		CommandBase: command.NewCommandBase("delete", "Delete a record from the vault"),
	}
}

func (cmd *DeleteCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)
	cmd.search = flags.NewSearchFlags(cmd.Flags)

	return nil
}

func (cmd DeleteCommand) Run(args []string) error {
	cmd.ParseFlags(args)

	id, err := cmd.deleteRecord()
	if err != nil {
		return err
	}

	style.BoldDelete.Printf("[-] Deleted Record: %s\n", id.String())
	return nil
}

func (cmd DeleteCommand) deleteRecord() (uuid.UUID, error) {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return uuid.Nil, err
	}
	defer v.Close()

	name, err := cmd.search.Select(v)
	if err != nil {
		return uuid.Nil, err
	}

	if util.Prompt("Confirm NAME: ") != name {
		return uuid.Nil, errors.New("names do not match")
	}

	return v.DeleteRecord(name)
}
