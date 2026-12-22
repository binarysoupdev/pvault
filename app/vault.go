package app

import (
	"fmt"
	"pvault/app/flags"

	"github.com/binarysoupdev/go-commando/command"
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

	path, n, err := v.Backup(path)
	if err != nil {
		return err
	}

	style.BoldCreate.Printf("[+] Created Backup: %s\n", path)
	fmt.Printf("[%d] files backed\n", n)
	return nil
}

func (cmd VaultCommand) status() error {
	v, err := cmd.vault.OpenLocal()
	if err != nil {
		return err
	}
	defer v.Close()

	style.Success.Printf("Loaded: %s\n", v.Path)
	fmt.Printf("[%d] records found\n", len(v.Map))

	return nil
}
