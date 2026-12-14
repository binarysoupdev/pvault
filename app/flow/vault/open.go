package vault_flow

import (
	remote_flow "pvault/app/flow/vault/remote"
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
)

func OpenLocalOrRemote(local string, remote remote_flow.RemoteFlow) (Vault, error) {
	if remote.HasAddress() {
		return remote.ConnectToVault()
	} else {
		return OpenCurrentVault(local)
	}
}

func OpenCurrentVault(path string) (vault.Vault, error) {
	v, err := OpenLegacyVault(path)
	if err != nil {
		return vault.Vault{}, err
	}

	if v.IsOutOfDate() {
		return vault.Vault{}, errors.Format("vault (@v%d) out-of-date (run \"vault -upgrade\" to repair)", v.GetVersion())
	}

	return v, nil
}

func OpenLegacyVault(path string) (vault.Vault, error) {
	v, err := vault.Open(path)

	if errors.Is[vault.ErrorNotFound](err) {
		return vault.Vault{}, errors.New("vault not found (run \"vault -init\" to create)")
	}
	if err != nil {
		return vault.Vault{}, errors.Chain(err, "error opening vault (unsupported or malformed)")
	}

	if err := v.OpenLog(); err != nil {
		return vault.Vault{}, err
	}

	return v, nil
}
