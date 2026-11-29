package client

import (
	"errors"
	"pvault/vault/record"

	"github.com/google/uuid"
)

func (v VaultClient) ValidateRecord(r record.Record) error {
	return errors.New("not implemented")
}

func (v VaultClient) SaveRecord(r record.Record, password string) error {
	return errors.New("not implemented")
}

func (v VaultClient) LoadRecord(name string, password string) (record.Record, error) {
	return nil, errors.New("not implemented")
}

func (v VaultClient) DeleteRecord(name string) (uuid.UUID, error) {
	return uuid.Nil, errors.New("not implemented")
}
