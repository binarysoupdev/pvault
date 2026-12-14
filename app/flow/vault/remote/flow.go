package remote_flow

import (
	"flag"
	"net"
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
	c, err := net.Dial("tcp", *f.remoteAddr)
	if err != nil {
		return Vault{}, err
	}

	//TODO: encrypt connection

	return Vault{
		Conn: c,
	}, nil
}
