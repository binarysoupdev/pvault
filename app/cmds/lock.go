package cmds

import (
	"encoding/json"
	"fmt"
	"os"
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	"pvault/app/flow/prompt"
	"pvault/vault"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type LockCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]
}

func NewLockCommand(configLoader json.Loader[config.Config]) *LockCommand {
	return &LockCommand{
		CommandBase:   command.NewCommandBase("lock", "Lock a record in the vault"),
		ConfigCommand: command.NewConfigCommand(configLoader),
	}
}

func (cmd *LockCommand) Initialize() error {
	err := config_flow.LoadConfig(&cmd.ConfigCommand)
	if err != nil {
		return err
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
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
	v, err := vault.Open(cmd.Config.VaultPath)
	if err != nil {
		return err
	}
	defer v.Close()

	if err := v.ValidateRecord(r); err != nil {
		return fmt.Errorf("invalid record: %s", err)
	}
	style.Success.Println("[=] Record Verified")

	password := prompt.Password("Enter PASSWORD: ")
	if prompt.Password("Verify PASSWORD: ") != password {
		return errors.New("passwords do not match")
	}

	return v.SaveRecord(r, func() string { return password })
}
