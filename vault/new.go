package vault

import (
	"io"
	"log"
	"os"
	db_v3 "pvault/vault/database/encoder/v3"
	"pvault/vault/index"
	"pvault/vault/meta"
	meta_v1 "pvault/vault/meta/encoder/v1"

	"github.com/binarysoupdev/go-extensions/errors"
)

func New(path, nickname string) Vault {
	return Vault{
		Path:            path,
		MetaEncoder:     meta_v1.Encoder{},
		DatabaseEncoder: db_v3.Encoder{},
		Meta:            meta.New(db_v3.VERSION, nickname),
		Map:             index.IndexMap{},
		Log:             log.New(io.Discard, "", log.Ldate|log.Ltime),
	}
}

func InitializeNew(path, name string) (Vault, error) {
	_, err := os.Stat(path)
	if err == nil || !os.IsNotExist(err) {
		return Vault{}, errors.New("vault path already exists")
	}

	err = os.MkdirAll(path, 0755)
	if err != nil {
		return Vault{}, errors.Chain(err, "error creating vault directory")
	}

	v := New(path, name)

	err = v.SaveMetadata()
	if err != nil {
		return Vault{}, err
	}

	err = v.SaveIndex()
	if err != nil {
		return Vault{}, err
	}

	if err := v.OpenLog(); err == nil {
		v.Log.Printf("[+] vault initialized @v%d\n", v.Meta.DatabaseVersion)
	}

	return v, nil
}
