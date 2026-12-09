package remote_flow

import (
	"flag"
	"pvault/app/flow/prompt"
	vault_flow "pvault/app/flow/vault"

	"github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type RemoteFlow struct {
	localPath  string
	remoteAddr *string
}

func NewRemoteFlow(flags *flag.FlagSet, local string) RemoteFlow {
	return RemoteFlow{
		localPath:  local,
		remoteAddr: flags.String("remote", "", "address of a remote vault"),
	}
}

func (f RemoteFlow) ConnectToVault() (vault_flow.Vault, error) {
	if *f.remoteAddr == "" {
		return vault_flow.OpenCurrentVault(f.localPath)
	}

	c, err := net.ConnectSecureHost(*f.remoteAddr, f.promptPassword)
	if err != nil {
		return nil, errors.Chain(err, "error connecting to remote vault")
	}
	style.Create.Printf("Connected to: %s\n", c.RemoteAddr())

	return Vault{
		conn: c,
	}, nil
}

func (RemoteFlow) promptPassword() string {
	return prompt.Password("Host PASSWORD: ")
}
