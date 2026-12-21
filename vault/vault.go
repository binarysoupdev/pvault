package vault

import (
	"io"
	"log"
	"os"
	"path/filepath"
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
	v.Log, v.logFile = openLog(path)

	if err := v.SaveIndex(); err != nil {
		return Vault{}, err
	}

	v.Log.Println("[+] vault initialized")
	return v, nil
}

func Open(path string) (Vault, error) {
	v := New(path)
	v.Log, v.logFile = openLog(path)

	return v, v.LoadIndex()
}

func (v Vault) Close() error {
	if v.logFile != nil {
		return v.logFile.Close()
	}
	return nil
}

func openLog(path string) (*log.Logger, *os.File) {
	file, err := os.OpenFile(filepath.Join(path, "log.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err == nil {
		return log.New(file, "", log.Ldate|log.Ltime), file
	} else {
		return log.New(io.Discard, "", 0), nil
	}
}
