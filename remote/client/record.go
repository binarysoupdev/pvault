package client

import (
	"pvault/remote/host"
	"pvault/vault/record"
	record_v3 "pvault/vault/record/encoder/v3"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

func (v VaultClient) ValidateRecord(r record.Record) error {
	return errors.New("not implemented")
}

func (v VaultClient) SaveRecord(r record.Record, password string) error {
	return errors.New("not implemented")
}

func (v VaultClient) DeleteRecord(name string) (uuid.UUID, error) {
	return uuid.Nil, errors.New("not implemented")
}

func (v VaultClient) LoadRecord(name string, password string) (record.Record, error) {
	e := record_v3.Encoder{}

	req := host.RecordRequest{
		EncoderVersion: record_v3.VERSION,
		Name:           name,
		Password:       password,
	}
	if err := sendRequest(v, host.REQ_LOAD_RECORD, req); err != nil {
		return nil, err
	}

	if err := v.checkResponse(); err != nil {
		return nil, err
	}

	r, err := e.DecodeRecord(v.Client, "")
	if err != nil {
		return nil, errors.Chain(err, "error decoding record from host")
	}

	return r, nil
}
