package vault_flow

import (
	"pvault/vault/record"

	"github.com/google/uuid"
)

type Vault interface {
	Close() error

	SearchNames(term string) ([]string, error)

	ValidateRecord(r record.Record) error
	SaveRecord(r record.Record, password string) error
	LoadRecord(name string, password string) (record.Record, error)
	DeleteRecord(name string) (uuid.UUID, error)
}
