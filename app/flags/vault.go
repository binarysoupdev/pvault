package flags

import (
	"flag"
	"net"
	"path/filepath"
	"pvault/app/util"
	"pvault/build"
	"pvault/vault"
	"pvault/vault/conn"
	"pvault/vault/record"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
	"github.com/google/uuid"
)

type Vault interface {
	Close() error

	SearchNames(term string) ([]string, error)
	SearchRecords(term string) ([]vault.SearchRecord, error)

	ValidateRecord(r record.Record) error
	SaveRecord(r record.Record, password record.PasswordFunc) error
	LoadRecord(name string, password record.PasswordFunc) (record.Record, error)
	DeleteRecord(name string) (uuid.UUID, error)
}

type VaultFlags struct {
	path   *string
	remote *string
}

func NewVaultFlags(flags *flag.FlagSet) VaultFlags {
	return VaultFlags{
		path: flags.String("vault", filepath.Join(build.DataPath(), "vault"), "the vault path"),
	}
}

func NewVaultFlagsWithRemote(flags *flag.FlagSet) VaultFlags {
	v := NewVaultFlags(flags)
	v.remote = flags.String("remote", "", "address of a remote vault")
	return v
}

func (f VaultFlags) InitializeNew() (vault.Vault, error) {
	return vault.InitializeNew(*f.path)
}

func (f VaultFlags) OpenLocal() (vault.Vault, error) {
	return vault.Open(*f.path)
}

func (f VaultFlags) OpenRemote() (conn.Client, error) {
	c, err := net.Dial("tcp", *f.remote)
	if err != nil {
		return conn.Client{}, err
	}

	crypt, err := crypt.EncryptClientConn(c, f.promptPassword)
	if err != nil {
		return conn.Client{}, errors.Chain(err, "error encrypting connection")
	}

	style.Create.Printf("[+] Connected to Host: %s\n", c.RemoteAddr().String())
	return conn.NewClient(crypt, c), nil
}

func (f VaultFlags) OpenLocalOrRemote() (Vault, error) {
	if f.remote == nil || *f.remote == "" {
		return f.OpenLocal()
	} else {
		return f.OpenRemote()
	}
}

func (VaultFlags) promptPassword() string {
	return util.PromptPassword("Host PASSWORD: ")
}
