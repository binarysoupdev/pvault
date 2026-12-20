package flags

import (
	"flag"
	"path/filepath"
	"pvault/build"
	"pvault/vault"
)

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
