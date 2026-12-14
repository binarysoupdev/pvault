package remote_flow

import (
	"encoding/json"
	"pvault/vault"
	"pvault/vault/record"
	record_v3 "pvault/vault/record/encoder/v3"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

func (Vault) ValidateRecord(r record.Record) error {
	return errors.New("not implemented")
}

func (Vault) SaveRecord(r record.Record, password string) error {
	return errors.New("not implemented")
}

func (Vault) DeleteRecord(name string) (uuid.UUID, error) {
	return uuid.Nil, errors.New("not implemented")
}

func (v Vault) LoadRecord(name string, password string) (record.Record, error) {
	req := vault.RecordRequest{
		EncoderVersion: record_v3.VERSION,
		Name:           name,
		Password:       password,
	}

	if _, err := v.Write([]byte{vault.REQUEST_LOAD_RECORD}); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(v).Encode(req); err != nil {
		return nil, err
	}

	if err := v.checkResponse(); err != nil {
		return nil, err
	}

	//TODO: fix
	r, err := record_v3.Encoder{}.DecodeRecord(v, "")
	if err != nil {
		return nil, errors.Chain(err, "error decoding record from host")
	}

	return r, nil
}
