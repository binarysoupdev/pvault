package client

import (
	"github.com/binarysoupdev/cryptool/net/client"
	"github.com/binarysoupdev/go-extensions/errors"
)

type VaultClient struct {
	client.Client
}

func ConnectToVault(address string) (VaultClient, error) {
	c, err := client.Connect(address)
	if err != nil {
		return VaultClient{}, errors.Chain(err, "error connecting to remote vault")
	}

	// TODO: request information (vault version, encoder version, etc.)

	return VaultClient{
		Client: c,
	}, nil
}

func (v VaultClient) Close() error {
	return v.Client.Close()
}

func (v VaultClient) RemoteAddress() string {
	return v.RemoteAddr().String()
}
