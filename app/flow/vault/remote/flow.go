package remote_flow

import (
	"flag"
	"net"
	"pvault/app/flow/prompt"
	"pvault/vault/remote"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type RemoteFlow struct {
	addr *string
}

func NewRemoteFlow(flags *flag.FlagSet) RemoteFlow {
	return RemoteFlow{
		addr: flags.String("remote", "", "address of a remote vault"),
	}
}

func (f RemoteFlow) HasAddress() bool {
	return *f.addr != ""
}

func (f RemoteFlow) ConnectToVault() (remote.Client, error) {
	conn, err := net.Dial("tcp", *f.addr)
	if err != nil {
		return remote.Client{}, err
	}

	cryptConn, err := crypt.EncryptClientConn(conn, f.promptPassword)
	if err != nil {
		return remote.Client{}, errors.Chain(err, "error encrypting connection")
	}

	style.Create.Printf("[+] Connected to Host: %s\n", conn.RemoteAddr().String())
	return remote.NewClient(cryptConn, conn), nil
}

func (RemoteFlow) promptPassword() string {
	return prompt.Password("Host PASSWORD: ")
}
