package flags

import (
	"flag"
	"pvault/app/util"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-extensions/errors"
)

type InputFlags struct {
	path *string
}

func NewInputFlags(flags *flag.FlagSet) InputFlags {
	return InputFlags{
		path: flags.String("in", "", "the input record path"),
	}
}

func (f InputFlags) Path() string {
	return *f.path
}

func (f InputFlags) ValidatePath() error {
	if *f.path == "" {
		return errors.New("in: cannot be empty")
	}
	return nil
}

func (f InputFlags) LoadRecord() (record.Record, error) {
	return util.DecodeJSONFile[types.PasswordRecord](*f.path)
}
