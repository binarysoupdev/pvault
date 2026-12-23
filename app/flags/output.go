package flags

import (
	"flag"
	"os"
	"path/filepath"
	"pvault/app/util"
	"pvault/vault/record"

	"github.com/binarysoupdev/go-extensions/errors"
)

type OutputFlags struct {
	path *string
}

func NewOutputFlags(flags *flag.FlagSet) OutputFlags {
	return OutputFlags{
		path: flags.String("out", ".", "the output record path"),
	}
}

func (f OutputFlags) Path() string {
	return *f.path
}

func (f OutputFlags) ValidatePath() error {
	if stat, err := os.Stat(*f.path); err != nil || !stat.IsDir() {
		return errors.New("out: invalid path")
	}
	return nil
}

func (f OutputFlags) SaveRecord(r record.Record) (string, error) {
	path := filepath.Join(*f.path, r.GetID().String()+".json")
	return path, util.EncodeJSONFile(r, path, "    ")
}
