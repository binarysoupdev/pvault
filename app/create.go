package app

import (
	"fmt"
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

	vault  flags.VaultFlags
	output flags.OutputFlags
}

func NewCreateCommand() *CreateCommand {
	return &CreateCommand{
		CommandBase: command.NewCommandBase("create", "Create a new vault record"),
	}
}

func (cmd *CreateCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)
	cmd.output = flags.NewOutputFlags(cmd.Flags)

	return nil
}

func (cmd CreateCommand) Run(args []string) error {
	name := cmd.Flags.String("name", "", "name of the record")
	pass := cmd.Flags.Uint("password", 0, "populate the password field with a random n-len string")
	cmd.ParseFlags(args)

	if *name == "" {
		return errors.New("name: cannot be empty")
	}
	if err := cmd.output.ValidatePath(); err != nil {
		return err
	}

	r, err := cmd.newRecord(*name, *pass)
	if err != nil {
		return err
	}

	if err := cmd.saveRecord(r); err != nil {
		return err
	}
	style.BoldCreate.Printf("[+] Created Record: %s\n", r.GetID().String())

	path, err := cmd.output.SaveRecord(r)
	if err != nil {
		return fmt.Errorf("error saving output record: %s", err)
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
	if r.Password, err = util.NewRandomPassword(passLen); err != nil {
		return nil, fmt.Errorf("password: %s", err)
	}
	return r, nil
}

func (cmd CreateCommand) saveRecord(r record.Record) error {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}
	defer v.Close()

	return v.SaveRecord(r, nil)
}
