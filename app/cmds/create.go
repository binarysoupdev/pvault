package cmds

import (
	json_std "encoding/json"
	"os"
	"path/filepath"
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	password_flow "pvault/app/flow/password"
	"pvault/vault"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
	"github.com/binarysoupdev/got-style/style"
)

type CreateCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]
}

func NewCreateCommand(configLoader json.Loader[config.Config]) *CreateCommand {
	return &CreateCommand{
		CommandBase:   command.NewCommandBase("create", "Create a new vault record"),
		ConfigCommand: command.NewConfigCommand(configLoader),
	}
}

func (cmd *CreateCommand) Initialize() error {
	err := config_flow.LoadConfig(&cmd.ConfigCommand)
	if err != nil {
		return err
	}

	err = cmd.Config.ValidateOutputPath()
	if err != nil {
		return err
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
	return nil
}

func (cmd CreateCommand) Run(args []string) error {
	name := cmd.Flags.String("name", "", "name of the record")
	pass := cmd.Flags.Int("pass", 0, "populate the password field with a random n-len string")
	cmd.ParseFlags(args)

	if *name == "" {
		return errors.New("\"name\" cannot be empty")
	}
	if *pass > MAX_PASS_LENGTH {
		return errors.Format("\"pass\" cannot be greater than %d", MAX_PASS_LENGTH)
	}

	r := types.NewPasswordRecord(*name)
	if *pass > 0 {
		r.Password = password_flow.NewRandom(*pass)
	}

	if err := cmd.createRecord(r); err != nil {
		return err
	}
	style.BoldCreate.Printf("[+] Created Record: %s\n", r.GetID().String())

	path, err := cmd.outputRecord(r)
	if err != nil {
		return err
	}
	style.Create.Printf("[+] %s\n", path)

	return nil
}

func (cmd CreateCommand) createRecord(r record.Record) error {
	v, err := vault.Open(cmd.Config.VaultPath)
	if err != nil {
		return err
	}
	defer v.Close()

	return v.SaveRecord(r, nil)
}

func (cmd CreateCommand) outputRecord(r record.Record) (string, error) {
	path := filepath.Join(cmd.Config.OutputPath, r.GetID().String()+".json")

	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	return path, json_std.NewEncoder(file).Encode(r)
}
