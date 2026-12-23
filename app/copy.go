package app

import (
	"fmt"
	"pvault/app/flags"
	"pvault/app/util"
	"pvault/tools/clipboard"
	"pvault/tools/qrcode"
	"pvault/vault/record"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/got-style/style"
)

type CopyCommand struct {
	command.CommandBase
	command.FlagCommand

	vault  flags.VaultFlags
	search flags.SearchFlags

	clipboard clipboard.Clipboard
	qrcode    qrcode.Renderer
}

func NewCopyCommand(clipboard clipboard.Clipboard, qrcode qrcode.Renderer) *CopyCommand {
	return &CopyCommand{
		CommandBase: command.NewCommandBase("copy", "Copy password/username of a record"),
		clipboard:   clipboard,
		qrcode:      qrcode,
	}
}

func (cmd *CopyCommand) Initialize() error {
	if err := cmd.clipboard.CheckUnsupported(); err != nil {
		fmt.Printf("%s %s\n", style.Warning.Sprint("WARNING:"), err)
	}

	cmd.InitFlagSet(cmd.Name, cmd.Description)
	cmd.vault = flags.NewVaultFlagsWithRemote(cmd.Flags)
	cmd.search = flags.NewSearchFlags(cmd.Flags)

	return nil
}

func (cmd CopyCommand) Run(args []string) error {
	qr := cmd.Flags.Bool("qr", false, "render as a qrcode")
	show := cmd.Flags.Bool("show", false, "print to console")
	cmd.ParseFlags(args)

	r, err := cmd.loadRecord()
	if err != nil {
		return err
	}
	style.BoldInfo.Printf("[=] Loaded Record: %s\n", r.GetID().String())

	switch {
	case *qr:
		return cmd.copyToQRCode(r)
	case *show:
		return cmd.copyToTerminal(r)
	default:
		return cmd.copyToClipboard(r)
	}
}

func (cmd CopyCommand) loadRecord() (record.Record, error) {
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

func (cmd CopyCommand) promptPassword() string {
	return util.PromptPassword("Enter PASSWORD: ")
}

func (cmd CopyCommand) copyToTerminal(r record.Record) error {
	fmt.Println(r.Copy())
	return nil
}

func (cmd CopyCommand) copyToQRCode(r record.Record) error {
	if err := cmd.qrcode.RenderToStdout(r.Copy()); err != nil {
		return fmt.Errorf("error rendering qr-code: %s", err)
	}
	return nil
}

func (cmd CopyCommand) copyToClipboard(r record.Record) error {
	if err := cmd.clipboard.Write(r.Copy()); err != nil {
		return fmt.Errorf("error copying to clipboard: %s", err)
	}

	style.Info.Println("copied to clipboard")
	return nil
}
