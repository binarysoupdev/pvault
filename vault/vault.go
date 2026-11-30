package vault

import (
	"log"
	"os"
	"path/filepath"
	"pvault/vault/database"
	"pvault/vault/index"
	"pvault/vault/meta"

	"github.com/binarysoupdev/go-extensions/errors"
)

type Vault struct {
	Path            string
	MetaEncoder     meta.Encoder
	DatabaseEncoder database.Encoder

	Meta meta.Metadata
	Map  index.IndexMap

	Log *log.Logger
}

func (v Vault) Close() error {
	return nil
}

func (v Vault) GetVersion() int {
	return v.Meta.DatabaseVersion
}

func (v Vault) OpenLog() error {
	file, err := os.OpenFile(filepath.Join(v.Path, "log.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return errors.Chain(err, "error opening log file")
	}

	v.Log.SetOutput(file)
	return nil
}
