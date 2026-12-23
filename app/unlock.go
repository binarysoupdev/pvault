package app

import (
	"fmt"
	"pvault/app/flags"
	"pvault/app/util"
	"pvault/vault/record"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/got-style/style"
)

type UnlockCommand struct {
	command.CommandBase
	command.FlagCommand

	vault  flags.VaultFlags
	search flags.SearchFlags
	output flags.OutputFlags
}

func NewUnlockCommand() *UnlockCommand {
	return &UnlockCommand{
		CommandBase: command.NewCommandBase("unlock", "Unlock a record from the vault"),
	}
}

func (cmd *UnlockCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlagsWithRemote(cmd.Flags)
	cmd.search = flags.NewSearchFlags(cmd.Flags)
	cmd.output = flags.NewOutputFlags(cmd.Flags)

	return nil
}

func (cmd UnlockCommand) Run(args []string) error {
	cmd.ParseFlags(args)

	if err := cmd.output.ValidatePath(); err != nil {
		return err
	}

	r, err := cmd.loadRecord()
	if err != nil {
		return err
	}
	style.BoldInfo.Printf("[=] Loaded Record: %s\n", r.GetID().String())

	path, err := cmd.output.SaveRecord(r)
	if err != nil {
		return fmt.Errorf("error saving output record: %s", err)
	}
	style.Create.Printf("[+] %s\n", path)

	return nil
}

func (cmd UnlockCommand) loadRecord() (record.Record, error) {
	v, err := cmd.vault.OpenLocalOrRemote()
	if err != nil {
		return nil, err
	}
	defer v.Close()

	name, err := cmd.search.Select(v)
	if err != nil {
		return nil, err
	}

	return v.LoadRecord(name, cmd.promptPassword)
}

func (cmd UnlockCommand) promptPassword() string {
	return util.PromptPassword("Enter PASSWORD: ")
}
