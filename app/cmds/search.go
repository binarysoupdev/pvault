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

	search search_flow.SearchFlow
	remote remote_flow.RemoteFlow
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
	cmd.search = search_flow.NewSearchFlow(cmd.Flags)
	cmd.remote = remote_flow.NewRemoteFlow(cmd.Flags)

	return nil
}

func (cmd SearchCommand) Run(args []string) error {
	cmd.ParseFlags(args)

	names, err := cmd.searchNames(remote, search)
	if err != nil {
		return err
	}

	search.Display(names)
	return nil
}

func (cmd SearchCommand) searchNames(remote remote_flow.RemoteFlow, search search_flow.SearchFlow) ([]string, error) {
	v, err := vault_flow.OpenLocalOrRemote(cmd.Config.VaultPath, remote)
	if err != nil {
		return nil, err
	}
	defer v.Close()

	return search.SearchNames(v)
}
