package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"pvault/app/flags"
	"pvault/app/util"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/got-style/style"
)

type UnlockCommand struct {
	command.CommandBase
	command.FlagCommand

	vault  flags.VaultFlags
	search flags.SearchFlags
}

func NewUnlockCommand() *UnlockCommand {
	return &UnlockCommand{
		CommandBase: command.NewCommandBase("unlock", "Unlock a record from the vault"),
	}
}

func (cmd *UnlockCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)
	cmd.search = flags.NewSearchFlags(cmd.Flags)

	return nil
}

func (cmd UnlockCommand) Run(args []string) error {
	out := cmd.Flags.String("out", ".", "output path for the new record")
	cmd.ParseFlags(args)

	r, err := cmd.loadRecord()
	if err != nil {
		return err
	}
	style.BoldInfo.Printf("[=] Loaded Record: %s\n", r.GetID().String())

	path := filepath.Join(*out, r.GetID().String()+".json")
	if err := cmd.outputRecord(r, path); err != nil {
		return fmt.Errorf("error saving output record: %s", err)
	}
	style.Create.Printf("[+] %s\n", path)

	return nil
}

func (cmd UnlockCommand) loadRecord() (record.Record, error) {
	v, err := cmd.vault.OpenLocal()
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

	if v, ok := r.(*types.LegacyRecord); ok {
		return v.Upgrade(), nil
	}
	return r, nil
}

func (cmd UnlockCommand) outputRecord(r record.Record, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	e := json.NewEncoder(file)
	e.SetIndent("", "    ")

	return e.Encode(r)
}

func (cmd UnlockCommand) promptPassword() string {
	return util.PromptPassword("Enter PASSWORD: ")
}
