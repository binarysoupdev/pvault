package app

import (
	"fmt"
	"os"
	"pvault/app/flags"
	"pvault/app/util"
	"pvault/vault/record"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type LockCommand struct {
	command.CommandBase
	command.FlagCommand

	vault flags.VaultFlags
	input flags.InputFlags
}

func NewLockCommand() *LockCommand {
	return &LockCommand{
		CommandBase: command.NewCommandBase("lock", "Lock a record in the vault"),
	}
}

func (cmd *LockCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)
	cmd.input = flags.NewInputFlags(cmd.Flags)

	return nil
}

func (cmd LockCommand) Run(args []string) error {
	cmd.ParseFlags(args)

	if err := cmd.input.ValidatePath(); err != nil {
		return err
	}

	r, err := cmd.input.LoadRecord()
	if err != nil {
		return fmt.Errorf("invalid input record: %s", err)
	}

	if err := cmd.saveRecord(r); err != nil {
		return err
	}
	style.BoldCreate.Printf("[+] Saved Record: %s\n", r.GetID().String())

	if err := os.Remove(cmd.input.Path()); err != nil {
		return err
	}
	style.Delete.Printf("[-] %s\n", cmd.input.Path())

	return nil
}

func (cmd LockCommand) saveRecord(r record.Record) error {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}
	defer v.Close()

	if err := v.ValidateRecord(r); err != nil {
		return err
	}
	style.Success.Printf("[=] Record Verified: \"%s\"\n", r.GetName())

	// TODO: display warning if record will be overridden

	password := util.PromptPassword("New PASSWORD: ")
	if util.PromptPassword("Verify PASSWORD: ") != password {
		return errors.New("passwords do not match")
	}

	return v.SaveRecord(r, func() string { return password })
}
