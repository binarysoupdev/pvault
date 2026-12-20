package flags

import (
	"flag"
	"net"
	"pvault/app/flow/prompt"
	"pvault/vault"
	"pvault/vault/conn"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type ConnFlag struct {
	remote *string
	local  string
}

func NewConnFlag(flags *flag.FlagSet, local string) ConnFlag {
	return ConnFlag{
		remote: flags.String("remote", "", "address of a remote vault"),
		local:  local,
	}
}

func (f ConnFlag) ConnectToVault() (Vault, error) {
	if *f.remote != "" {
		return f.connectToHost()
	} else {
		return vault.Open(f.local)
	}
}

func (f ConnFlag) connectToHost() (conn.Client, error) {
	c, err := net.Dial("tcp", *f.remote)
	if err != nil {
		return conn.Client{}, err
	}

	crypt, err := crypt.EncryptClientConn(c, f.promptPassword)
	if err != nil {
		return conn.Client{}, errors.Chain(err, "error encrypting connection")
	}

	style.Create.Printf("[+] Connected to Host: %s\n", c.RemoteAddr().String())
	return conn.NewClient(crypt, c), nil
}

func (ConnFlag) promptPassword() string {
	return prompt.Password("Host PASSWORD: ")
}
