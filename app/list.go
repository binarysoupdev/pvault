package app

import (
	"fmt"
	"pvault/app/flags"
	"pvault/vault"
	"time"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/got-style/style"
)

type ListCommand struct {
	command.CommandBase
	command.FlagCommand

	vault  flags.VaultFlags
	search flags.SearchFlags
}

func NewListCommand() *ListCommand {
	return &ListCommand{
		CommandBase: command.NewCommandBase("list", "List records in the vault"),
	}
}

func (cmd *ListCommand) Initialize() error {
	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlagsWithRemote(cmd.Flags)
	cmd.search = flags.NewSearchFlags(cmd.Flags)

	return nil
}

func (cmd ListCommand) Run(args []string) error {
	md := cmd.Flags.Bool("markdown", false, "render as markdown")
	cmd.ParseFlags(args)

	records, err := cmd.searchRecords()
	if err != nil {
		return err
	}

	if *md {
		return cmd.renderMarkdown(records)
	} else {
		return cmd.printRecords(records)
	}
}

func (cmd ListCommand) searchRecords() ([]vault.SearchRecord, error) {
	v, err := cmd.vault.OpenLocalOrRemote()
	if err != nil {
		return nil, err
	}
	defer v.Close()

	return v.SearchRecords(cmd.search.Term())
}

func (cmd ListCommand) printRecords(records []vault.SearchRecord) error {
	style.New(style.BOLD, style.UNDERLINE).Printf("%d records\n", len(records))
	for _, r := range records {
		fmt.Printf("%s\t | %s\t | %s\t | %s\n", r.Name, r.Modified.Format(time.DateOnly), r.Hash, r.ID.String())
	}
	return nil
}

func (cmd ListCommand) renderMarkdown(records []vault.SearchRecord) error {
	// TODO: save to file

	fmt.Printf("%s | %d records\n---\n", time.Now().Format(time.DateOnly), len(records))
	fmt.Println("| Name | Mod Time | UUID | SHA-256 |")
	fmt.Println("|---|---|---|---|")

	for _, r := range records {
		fmt.Printf("| %s | %s | %s | %s |\n", r.Name, r.Modified.Format(time.DateOnly), r.ID.String(), r.Hash)
	}
	return nil
}
