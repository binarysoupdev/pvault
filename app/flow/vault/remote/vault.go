package remote_flow

import (
	"net"

	"github.com/binarysoupdev/cryptool/crypt"
)

type Vault struct {
	net.Conn
}

func ConnectToVault(addr string, password func() string) (Vault, error) {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return Vault{}, err
	}

	c, err = encryptConnection(c, password)
	if err != nil {
		return Vault{}, err
	}

	return Vault{
		Conn: c,
	}, nil
}

func encryptConnection(c net.Conn, password func() string) (net.Conn, error) {
	const CHALLENGE_SIZE = 256

	salt := make([]byte, crypt.SALT_SIZE)
	if _, err := c.Read(salt); err != nil {
		return nil, err
	}

	challenge := make([]byte, CHALLENGE_SIZE)
	if _, err := c.Read(challenge); err != nil {
		return nil, err
	}

	crypt := crypt.LoadFromPassword(password(), salt)
	if _, err := c.Write(crypt.Encrypt(challenge)); err != nil {
		return nil, err
	}

	if err := checkResponse(c); err != nil {
		return nil, err
	}
	return crypt.NewConn(c), nil
}
