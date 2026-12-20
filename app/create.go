package app

import (
	json_std "encoding/json"
	"os"
	"pvault/app/flags"
	"pvault/app/util"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type CreateCommand struct {
	command.CommandBase
	command.FlagCommand

	vault flags.VaultFlags
}

func NewCreateCommand() *CreateCommand {
	return &CreateCommand{
		CommandBase: command.NewCommandBase("create", "Create a new vault record"),
	}
}

func (cmd *CreateCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)

	return nil
}

func (cmd CreateCommand) Run(args []string) error {
	name := cmd.Flags.String("name", "", "name of the record")
	pass := cmd.Flags.Uint("pass", 0, "populate the password field with a random n-len string")
	out := cmd.Flags.String("out", "", "output path for the new record")
	cmd.ParseFlags(args)

	const MAX_PASS_LENGTH = 256

	if *name == "" {
		return errors.New("\"name\" cannot be empty")
	}

	r, err := cmd.newRecord(*name, *pass)
	if err != nil {
		return err
	}

	if err := cmd.saveRecord(r); err != nil {
		return err
	}
	style.BoldCreate.Printf("[+] Created Record: %s\n", r.GetID().String())

	path, err := cmd.outputRecord(r, *out)
	if err != nil {
		return err
	}
	style.Create.Printf("[+] %s\n", path)

	return nil
}

func (cmd CreateCommand) newRecord(name string, passLen uint) (record.Record, error) {
	r := types.NewPasswordRecord(name)
	if passLen == 0 {
		return r, nil
	}

	var err error
	r.Password, err = util.NewRandomPassword(passLen)
	return r, err
}

func (cmd CreateCommand) saveRecord(r record.Record) error {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}
	defer v.Close()

	return v.SaveRecord(r, nil)
}

func (cmd CreateCommand) outputRecord(r record.Record, path string) (string, error) {
	if path == "" {
		path = r.GetID().String() + ".json"
	}

	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	return path, json_std.NewEncoder(file).Encode(r)
}
