package main

// go build -tags=prod -ldflags="-s -w" -o pvault-prod

import (
	"fmt"
	"os"
	"pvault/app"
	"pvault/tools/clipboard"
	"pvault/tools/qrcode"
	"pvault/version"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/got-style/style"
)

func main() {
	runner := buildRunner()

	if len(os.Args) < 2 {
		printDefault(runner)
		return
	}

	if err := runner.RunCommand(os.Args[1], os.Args[2:]); err != nil {
		style.BoldError.Print("ERROR: ")
		fmt.Println(err)
	}
}

func printDefault(runner command.Runner) {
	version.Print()
	runner.ListCommands()
}

//=================================================

func buildRunner() command.Runner {
	clipboard := clipboard.AtottoClipboard{}
	qrcode := qrcode.Skip2Renderer{}

	return command.NewRunner(
		app.NewVaultCommand(),
		app.NewSearchCommand(),
		app.NewCreateCommand(),
		app.NewLockCommand(),
		app.NewUnlockCommand(),
		app.NewDeleteCommand(),
		app.NewCopyCommand(clipboard, qrcode),
		app.NewHostCommand(),
	)
}
