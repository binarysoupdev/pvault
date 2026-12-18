package config

import (
	"fmt"
	"os"

	"github.com/binarysoupdev/go-extensions/errors"
)

func (c Config) ValidateVersion() error {
	if c.Version < 1 || c.Version > VERSION {
		return errors.Format("unsupported config version \"%d\"", c.Version)
	}
	return nil
}

func (c Config) ValidateBackupPath() error {
	stat, err := os.Stat(c.BackupPath)
	if err != nil {
		return nil
	}

	if !stat.IsDir() {
		return errors.New("backup path is not a directory")
	}

	return nil
}

func (c Config) ValidateOutputPath() error {
	stat, err := os.Stat(c.OutputPath)
	if err != nil {
		return fmt.Errorf("output path \"%s\" not found/inaccessible", c.OutputPath)
	}

	if !stat.IsDir() {
		return fmt.Errorf("output path \"%s\" is not a directory", c.OutputPath)
	}

	return nil
}
