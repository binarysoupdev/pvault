package vault

import (
	"os"
	"path/filepath"
	"pvault/vault/index"
)

func (v Vault) IndexPath() string {
	return filepath.Join(v.Path, "VAULT")
}

func (v Vault) SaveIndex() error {
	file, err := os.Create(v.IndexPath())
	if err != nil {
		return err
	}
	defer file.Close()

	return index.NewEncoder(file).Encode(v.Map)
}

func (v *Vault) LoadIndex() error {
	file, err := os.Open(v.IndexPath())
	if err != nil {
		return err
	}
	defer file.Close()

	v.Map, err = index.NewDecoder(file).Decode()
	return err
}
