package vault

import (
	"pvault/vault/database"

	"github.com/binarysoupdev/go-extensions/errors"
)

func (v Vault) IsOutOfDate() bool {
	return v.GetVersion() < database.CURRENT_VERSION
}

func (v *Vault) Upgrade() error {
	if !v.IsOutOfDate() {
		return errors.New("vault is up-to-date")
	}
	oldVersion := v.GetVersion()

	new, err := v.DatabaseEncoder.Upgrade(v.Path)
	if err != nil {
		v.Log.Printf("[x] vault upgrade failed\n  %s\n", err)
		return errors.Chain(err, "error upgrading database")
	}

	v.DatabaseEncoder = new
	v.Meta.DatabaseVersion = new.GetVersion()

	if err = v.SaveMetadata(); err != nil {
		return err
	}

	v.Log.Printf("[+] upgraded database (@v%d -> @v%d)\n", oldVersion, new.GetVersion())
	return nil
}
