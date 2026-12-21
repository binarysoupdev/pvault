package vault

import (
	"fmt"
	"io"
	"log"
	"os"
	"pvault/vault/index"

	"github.com/binarysoupdev/go-extensions/errors"
)

type Vault struct {
	Path string
	Map  index.IndexMap

	Log     *log.Logger
	logFile *os.File
}

func New(path string) Vault {
	return Vault{
		Path: path,
		Map:  index.IndexMap{},
		Log:  log.New(io.Discard, "", 0),
	}
}

func InitializeNew(path string) (Vault, error) {
	if _, err := os.Stat(path); err == nil || !os.IsNotExist(err) {
		return Vault{}, errors.New("vault path already exists")
	}

	if err := os.MkdirAll(path, 0755); err != nil {
		return Vault{}, err
	}

	v := New(path)

	if err := v.openLog(); err != nil {
		return Vault{}, err
	}

	if err := v.SaveIndex(); err != nil {
		return Vault{}, err
	}

	v.Log.Println("[+] vault initialized")
	return v, nil
}

func Open(path string) (Vault, error) {
	v := New(path)
	if _, err := os.Stat(v.IndexPath()); err != nil {
		return Vault{}, fmt.Errorf("vault not found at path \"%s\"", path)
	}

	if err := v.openLog(); err != nil {
		return Vault{}, err
	}
	return v, v.LoadIndex()
}

func (v Vault) Close() error {
	if v.logFile != nil {
		return v.logFile.Close()
	}
	return nil
}
