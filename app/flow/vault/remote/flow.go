package remote_flow

import (
	"flag"
	"pvault/app/flow/prompt"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type RemoteFlow struct {
	remoteAddr *string
}

func NewRemoteFlow(flags *flag.FlagSet) RemoteFlow {
	return RemoteFlow{
		remoteAddr: flags.String("remote", "", "address of a remote vault"),
	}
}

func (f RemoteFlow) HasAddress() bool {
	return *f.remoteAddr != ""
}

func (f RemoteFlow) ConnectToVault() (Vault, error) {
	v, err := ConnectToVault(*f.remoteAddr, f.promptPassword)
	if err != nil {
		return Vault{}, errors.Chain(err, "error connection to remote vault")
	}

	style.Create.Printf("[+] Connected to Host: %s\n", v.RemoteAddr().String())
	return v, nil
}

func (RemoteFlow) promptPassword() string {
	return prompt.Password("Host PASSWORD: ")
}
