package flags

import (
	"flag"
	"path/filepath"
	"pvault/build"
	"pvault/vault"
	"pvault/vault/record"

	"github.com/google/uuid"
)

type Vault interface {
	Close() error

	SearchNames(term string) ([]string, error)

	ValidateRecord(r record.Record) error
	SaveRecord(r record.Record, password record.PasswordFunc) error
	LoadRecord(name string, password record.PasswordFunc) (record.Record, error)
	DeleteRecord(name string) (uuid.UUID, error)
}

type VaultFlags struct {
	path *string
}

func NewVaultFlags(flags *flag.FlagSet) VaultFlags {
	path := filepath.Join(build.DataPath(), "vault")

	return VaultFlags{
		path: flags.String("vault", path, "the vault path"),
	}
}

func (f VaultFlags) InitializeNew() (vault.Vault, error) {
	return vault.InitializeNew(*f.path)
}

func (f VaultFlags) OpenLocal() (vault.Vault, error) {
	return vault.Open(*f.path)
}
