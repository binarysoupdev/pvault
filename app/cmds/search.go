package cmds

import (
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	vault_flow "pvault/app/flow/vault"
	remote_flow "pvault/app/flow/vault/remote"
	search_flow "pvault/app/flow/vault/search"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/json"
)

type SearchCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]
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
	return nil
}

func (cmd SearchCommand) Run(args []string) error {
	search := search_flow.NewSearchFlow(cmd.Flags)
	remote := remote_flow.NewRemoteFlow(cmd.Flags)
	cmd.ParseFlags(args)

	v, err := vault_flow.OpenLocalOrRemote(cmd.Config.VaultPath, remote)
	if err != nil {
		return err
	}
	defer v.Close()

	names, err := vault_flow.SearchNames(v, *search.Term)
	if err != nil {
		return err
	}

	search.Display(names)
	return nil
}
