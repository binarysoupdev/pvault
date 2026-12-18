package cmds

import (
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	"pvault/app/flow/prompt"
	search_flow "pvault/app/flow/vault/search"
	"pvault/vault"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
	"github.com/binarysoupdev/got-style/style"
	"github.com/google/uuid"
)

type DeleteCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]

	search search_flow.SearchFlow
}

func NewDeleteCommand(configLoader json.Loader[config.Config]) *DeleteCommand {
	return &DeleteCommand{
		CommandBase:   command.NewCommandBase("delete", "Delete a record from the vault"),
		ConfigCommand: command.NewConfigCommand(configLoader),
	}
}

func (cmd *DeleteCommand) Initialize() error {
	err := config_flow.LoadConfig(&cmd.ConfigCommand)
	if err != nil {
		return err
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.search = search_flow.NewSearchFlow(cmd.Flags)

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
	v, err := vault.Open(cmd.Config.VaultPath)
	if err != nil {
		return uuid.Nil, err
	}
	defer v.Close()

	name, err := cmd.search.Select(v)
	if err != nil {
		return uuid.Nil, err
	}

	if prompt.Prompt("Confirm NAME: ") != name {
		return uuid.Nil, errors.New("names do not match")
	}

	return v.DeleteRecord(name)
}
