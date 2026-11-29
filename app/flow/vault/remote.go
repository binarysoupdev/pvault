package vault_flow

import (
	"pvault/remote/client"

	"github.com/binarysoupdev/got-style/style"
)

func OpenRemoteVault(path string) (client.VaultClient, error) {
	v, err := client.ConnectToVault(path)
	if err != nil {
		return client.VaultClient{}, nil
	}

	style.Create.Printf("Connected to: %s\n", v.RemoteAddress())
	return v, nil
}
