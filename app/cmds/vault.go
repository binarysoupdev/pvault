package cmds

import (
	"fmt"
	"pvault/app/config"
	config_flow "pvault/app/flow/config"
	vault_flow "pvault/app/flow/vault"
	"pvault/vault"
	"time"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/json"
	"github.com/binarysoupdev/got-style/style"
)

type VaultCommand struct {
	command.CommandBase
	command.FlagCommand
	command.ConfigCommand[config.Config]
}

func NewVaultCommand(configLoader json.Loader[config.Config]) *VaultCommand {
	return &VaultCommand{
		CommandBase:   command.NewCommandBase("vault", "Configure the vault"),
		ConfigCommand: command.NewConfigCommand(configLoader),
	}
}

func (cmd *VaultCommand) Initialize() error {
	err := config_flow.LoadConfig(&cmd.ConfigCommand)
	if err != nil {
		return err
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
	return nil
}

func (cmd VaultCommand) Run(args []string) error {
	init := cmd.Flags.Bool("init", false, "initialize the vault")
	backup := cmd.Flags.Bool("backup", false, "backup the vault to the backup directory")
	cmd.ParseFlags(args)

	style.BoldInfo.Printf("[=] Vault Path: \"%s\"\n", cmd.Config.VaultPath)

	if *init {
		return cmd.initialize(*nickname)
	}
	if *backup {
		return cmd.backup()
	}
	return cmd.validate()
}

func (cmd VaultCommand) initialize() error {
	if _, err := vault.InitializeNew(cmd.Config.VaultPath); err != nil {
		return err
	}

	style.BoldCreate.Printf("[+] New Vault Initialized: %s\n", cmd.Config.VaultPath)
	return nil
}

func (cmd VaultCommand) backup() error {
	v, err := vault_flow.OpenLegacyVault(cmd.Config.VaultPath)
	if err != nil {
		return err
	}

	return vault_flow.BackupVault(v, cmd.Config)
}

func (cmd VaultCommand) validate() error {
	v, err := vault_flow.OpenCurrentVault(cmd.Config.VaultPath)
	if err != nil {
		return err
	}

	style.Success.Printf("Verified vault \"%s\" (@v%d)\n", v.Meta.Nickname, v.GetVersion())
	fmt.Printf("Created on %s\n", v.Meta.CreationDate.Format(time.DateOnly))
	fmt.Printf("[%d] records found\n", len(v.Map))

	return nil
}
