package flags

import (
	"flag"
	"net"
	"pvault/app/util"
	"pvault/vault/conn"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type ConnFlags struct {
	remote *string
	vault  VaultFlags
}

func NewConnFlags(flags *flag.FlagSet, vault VaultFlags) ConnFlags {
	return ConnFlags{
		remote: flags.String("remote", "", "address of a remote vault"),
		vault:  vault,
	}
}

func (f ConnFlags) OpenLocalOrRemote() (Vault, error) {
	if *f.remote != "" {
		return f.OpenRemote()
	} else {
		return f.vault.OpenLocal()
	}
}

func (f ConnFlags) OpenRemote() (conn.Client, error) {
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

func (ConnFlags) promptPassword() string {
	return util.PromptPassword("Host PASSWORD: ")
}
