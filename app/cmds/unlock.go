package cmds

import (
	json_std "encoding/json"
	"os"
	"path/filepath"
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	"pvault/app/flow/prompt"
	search_flow "pvault/app/flow/vault/search"
	"pvault/vault"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
	"github.com/binarysoupdev/got-style/style"
)

type UnlockCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]

	search search_flow.SearchFlow
}

func NewUnlockCommand(configLoader json.Loader[config.Config]) *UnlockCommand {
	return &UnlockCommand{
		CommandBase:   command.NewCommandBase("unlock", "Unlock a record from the vault"),
		ConfigCommand: command.NewConfigCommand(configLoader),
	}
}

func (cmd *UnlockCommand) Initialize() error {
	err := config_flow.LoadConfig(&cmd.ConfigCommand)
	if err != nil {
		return err
	}

	err = cmd.Config.ValidateOutputPath()
	if err != nil {
		return errors.Chain(err, "error validating \"config.output_path\"")
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.search = search_flow.NewSearchFlow(cmd.Flags)

	return nil
}

func (cmd UnlockCommand) Run(args []string) error {
	cmd.ParseFlags(args)

	r, err := cmd.loadRecord()
	if err != nil {
		return err
	}
	style.BoldInfo.Printf("[=] Loaded Record: %s\n", r.GetID().String())

	path, err := cmd.outputRecord(r)
	if err != nil {
		return err
	}
	style.Create.Printf("[+] %s\n", path)

	return nil
}

func (cmd UnlockCommand) loadRecord() (record.Record, error) {
	v, err := vault.Open(cmd.Config.VaultPath)
	if err != nil {
		return nil, err
	}
	defer v.Close()

	name, err := cmd.search.Select(v)
	if err != nil {
		return nil, err
	}

	r, err := v.LoadRecord(name, cmd.promptPassword)
	if err != nil {
		return nil, err
	}

	if v, ok := r.(types.LegacyRecord); ok {
		return v.Upgrade(), nil
	}
	return r, nil
}

func (cmd UnlockCommand) outputRecord(r record.Record) (string, error) {
	path := filepath.Join(cmd.Config.OutputPath, r.GetID().String()+".json")

	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	return path, json_std.NewEncoder(file).Encode(r)
}

func (cmd UnlockCommand) promptPassword() string {
	return prompt.Password("Enter PASSWORD: ")
}
