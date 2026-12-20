package vault

import (
	"os"
	"path/filepath"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/file"
)

func (v Vault) Backup(path string) error {
	if err := os.MkdirAll(path, 0755); err != nil {
		return errors.Chain(err, "error creating backup directory")
	}

	if err := v.backupFile(path, v.IndexPath()); err != nil {
		return errors.Chain(err, "error backing index file")
	}
	errs := errors.Errors{}

	for _, id := range v.Map {
		err := v.backupFile(path, v.RecordPath(id))
		if err != nil {
			errs.Add(errors.Chain(err, "error backing record "+id.String()))
			continue
		}
	}

	return errs.Collapse("\n")
}

func (Vault) backupFile(dir string, src string) error {
	return file.Copy(filepath.Join(dir, filepath.Base(src)), src)
}
