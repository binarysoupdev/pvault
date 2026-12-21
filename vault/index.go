package vault

import (
	"fmt"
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

	if err := index.NewEncoder(file).Encode(v.Map); err != nil {
		v.Log.Printf("[x] saved index failed: %s\n", err)
		return fmt.Errorf("error encoding index: %s", err)
	}

	v.Log.Println("[+] saved index")
	return nil
}

func (v *Vault) LoadIndex() error {
	file, err := os.Open(v.IndexPath())
	if err != nil {
		return err
	}
	defer file.Close()

	v.Map, err = index.NewDecoder(file).Decode()
	if err != nil {
		v.Log.Printf("[x] load index failed: %s\n", err)
		return fmt.Errorf("error decoding index: %s", err)
	}

	v.Log.Println("[+] loaded index")
	return err
}
