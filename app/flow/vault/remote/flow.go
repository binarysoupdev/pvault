package remote_flow

import (
	"flag"
	"pvault/app/flow/prompt"
	vault_flow "pvault/app/flow/vault"
	"pvault/net"

	"github.com/binarysoupdev/cryptool/crypt"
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

func (f RemoteFlow) ConnectToVault() (vault_flow.Vault, error) {
	if *f.remoteAddr == "" {
		return vault_flow.OpenCurrentVault(f.localPath)
	}

	c, err := crypt_net.Connect(*f.remoteAddr)
	if err != nil {
		return nil, errors.Chain(err, "error connecting to remote vault")
	}
	style.Create.Printf("Connected to: %s\n", c.RemoteAddr())

	if err := f.encryptConnection(c); err != nil {
		c.Close()
		return nil, errors.Chain(err, "error encrypting connection")
	}
	style.Create.Println("Connection Secured")

	return Vault{
		Conn: c,
	}, nil
}

func (f RemoteFlow) encryptConnection(c *crypt_net.Conn) error {
	salt, err := c.ReadMessage()
	if err != nil {
		return errors.Chain(err, "error reading salt")
	}

	challenge, err := c.ReadMessage()
	if err != nil {
		return errors.Chain(err, "error reading challenge")
	}

	password := prompt.Password("Host PASSWORD: ")
	crypt := crypt.LoadFromPassword(password, salt)

	if err := c.WriteMessage(crypt.Encrypt(challenge)); err != nil {
		return errors.Chain(err, "error writing encrypted challenge")
	}

	if err := net.ReadResponse(c); err != nil {
		return err
	}

	c.SetEncryption(crypt)
	return nil
}
