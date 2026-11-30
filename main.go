package main

// go build -tags=prod -ldflags="-s -w" -o pvault-prod

import (
	"fmt"
	"os"
	"path/filepath"
	"pvault/app/cmds"
	"pvault/app/config"
	"pvault/build"
	"pvault/tools/clipboard"
	"pvault/tools/qrcode"
	"pvault/version"

	"github.com/binarysoupdev/go-commando/command"
	"github.com/binarysoupdev/go-extensions/json"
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
	configLoader := json.NewLoader[config.Config](configPath())
	clipboard := clipboard.AtottoClipboard{}
	qrcode := qrcode.Skip2Renderer{}

	return command.NewRunner(
		cmds.NewConfigCommand(configLoader),
		cmds.NewVaultCommand(configLoader),
		cmds.NewPasswordCommand(clipboard),
		cmds.NewSearchCommand(configLoader),
		cmds.NewCreateCommand(configLoader),
		cmds.NewLockCommand(configLoader),
		cmds.NewUnlockCommand(configLoader),
		cmds.NewDeleteCommand(configLoader),
		cmds.NewCopyCommand(configLoader, clipboard, qrcode),
		cmds.NewHostCommand(configLoader),
	)
}

func configPath() string {
	val := os.Getenv("CONFIG")
	if val != "" {
		return val
	}

	return filepath.Join(build.DataPath(), "config.json")
}
