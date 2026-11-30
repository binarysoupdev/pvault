package output_flow

import (
	"path/filepath"
	"pvault/app/config"
	record_v2 "pvault/vault/record/record/v2"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
	"github.com/binarysoupdev/got-style/style"
)

func SaveRecord(cfg config.Config, r record_v2.Record) error {
	err := cfg.ValidateOutputPath()
	if err != nil {
		return errors.Chain(err, "error validating \"config.output_path\"")
	}

	path := filepath.Join(cfg.OutputPath, r.ID.String()+".json")

	if err = json.MarshalFilePretty(r, path, "    "); err != nil {
		return errors.Chain(err, "error creating output record")
	}

	style.Create.Printf("[+] %s\n", path)
	return nil
}
