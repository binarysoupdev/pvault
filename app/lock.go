package app

import (
	"encoding/json"
	"fmt"
	"os"
	"pvault/app/flags"
	"pvault/app/util"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type LockCommand struct {
	command.CommandBase
	command.FlagCommand

	vault flags.VaultFlags
}

func NewLockCommand() *LockCommand {
	return &LockCommand{
		CommandBase: command.NewCommandBase("lock", "Lock a record in the vault"),
	}
}

func (cmd *LockCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)

	return nil
}

func (cmd LockCommand) Run(args []string) error {
	path := cmd.Flags.String("path", "", "path to the record JSON")
	cmd.ParseFlags(args)

	if *path == "" {
		return errors.New("\"path\" cannot be empty")
	}

	r, err := cmd.parseRecord(*path)
	if err != nil {
		return fmt.Errorf("invalid source record: %s", err)
	}

	if err := cmd.saveRecord(r); err != nil {
		return err
	}
	style.BoldCreate.Printf("[+] Saved Record: %s\n", r.GetID().String())

	if err = os.Remove(*path); err != nil {
		return err
	}

	style.Delete.Printf("[-] %s\n", *path)
	return nil
}

func (cmd LockCommand) parseRecord(path string) (record.Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var r types.PasswordRecord
	return r, json.NewDecoder(file).Decode(&r)
}

func (cmd LockCommand) saveRecord(r record.Record) error {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}
	defer v.Close()

	if err := v.ValidateRecord(r); err != nil {
		return fmt.Errorf("invalid record: %s", err)
	}
	style.Success.Println("[=] Record Verified")

	password := util.PromptPassword("Enter PASSWORD: ")
	if util.PromptPassword("Verify PASSWORD: ") != password {
		return errors.New("passwords do not match")
	}

	return v.SaveRecord(r, func() string { return password })
}
