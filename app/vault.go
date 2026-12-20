package app

import (
	"fmt"
	"path/filepath"
	"pvault/app/flags"
	"time"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type VaultCommand struct {
	command.CommandBase
	command.FlagCommand

	vault flags.VaultFlags
}

func NewVaultCommand() *VaultCommand {
	return &VaultCommand{
		CommandBase: command.NewCommandBase("vault", "Configure the vault"),
	}
}

func (cmd *VaultCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlags(cmd.Flags)

	return nil
}

func (cmd VaultCommand) Run(args []string) error {
	init := cmd.Flags.Bool("init", false, "initialize the vault")
	backup := cmd.Flags.String("backup", "", "backup the vault")
	cmd.ParseFlags(args)

	if *init {
		return cmd.initialize()
	}
	if *backup != "" {
		return cmd.backup(*backup)
	}
	return cmd.status()
}

func (cmd VaultCommand) initialize() error {
	v, err := cmd.vault.InitializeNew()
	if err != nil {
		return err
	}
	defer v.Close()

	style.BoldCreate.Printf("[+] New Vault Initialized: %s\n", v.Path)
	return nil
}

func (cmd VaultCommand) backup(path string) error {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}
	defer v.Close()

	path = filepath.Join(path, time.Now().Format(time.DateTime))

	if err := v.Backup(path); err != nil {
		return errors.Chain(err, "error backing vault")
	}

	style.BoldCreate.Printf("[+] Created Backup \"%s\"\n", path)
	return nil
}

func (cmd VaultCommand) status() error {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}
	defer v.Close()

	style.Success.Printf("Vault found at \"%s\"\n", v.Path)
	fmt.Printf("[%d] records found\n", len(v.Map))

	return nil
}
