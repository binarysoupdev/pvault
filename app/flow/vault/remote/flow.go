package remote_flow

import (
	"flag"
	vault_flow "pvault/app/flow/vault"

	crypt_net "github.com/binarysoupdev/cryptool/net"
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

func (f RemoteFlow) OpenVault() (vault_flow.Vault, error) {
	if *f.remoteAddr == "" {
		return vault_flow.OpenCurrentVault(f.localPath)
	}

	c, err := crypt_net.ConnectClient(*f.remoteAddr)
	if err != nil {
		return Client{}, errors.Chain(err, "error connecting to remote vault")
	}
	style.Create.Printf("Connected to: %s\n", c.RemoteAddr())

	return Client{
		Client: c,
	}, nil
}
