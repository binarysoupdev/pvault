package remote_flow

import (
	"flag"
	"io"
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
	c, err := net.Dial("tcp", *f.addr)
	if err != nil {
		return remote.Client{}, errors.ChainFormat(err, "error dialing vault at address %s", *f.addr)
	}

	c, err = encryptConnection(c)
	if err != nil {
		return remote.Client{}, errors.Chain(err, "error encrypting connection")
	}

	style.Create.Printf("[+] Connected to Host: %s\n", c.RemoteAddr().String())
	return remote.NewClient(c), nil
}

func encryptConnection(c net.Conn) (net.Conn, error) {
	const CHALLENGE_SIZE = 256

	salt := make([]byte, crypt.SALT_SIZE)
	if _, err := io.ReadFull(c, salt); err != nil {
		return nil, err
	}

	challenge := make([]byte, CHALLENGE_SIZE)
	if _, err := io.ReadFull(c, challenge); err != nil {
		return nil, err
	}

	password := prompt.Password("Host PASSWORD: ")

	crypt := crypt.LoadFromPassword(password, salt)
	if _, err := c.Write(crypt.Encrypt(challenge)); err != nil {
		return nil, err
	}

	res := []byte{0}
	if _, err := c.Read(res); err != nil {
		return nil, err
	}

	if res[0] != 0 { // FAIL
		return nil, errors.New("authentication failed")
	}
	return crypt.NewConn(c), nil
}
