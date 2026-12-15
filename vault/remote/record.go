package remote

import (
	"encoding/json"
	"io"
	"pvault/vault/record"
	record_encoder "pvault/vault/record/encoder"
	record_v3 "pvault/vault/record/encoder/v3"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

type recordRequest struct {
	EncoderVersion uint
	Name           string
	Password       string
}

func (Client) ValidateRecord(r record.Record) error {
	return errors.New("not implemented")
}

func (Client) SaveRecord(r record.Record, password string) error {
	return errors.New("not implemented")
}

func (Client) DeleteRecord(name string) (uuid.UUID, error) {
	return uuid.Nil, errors.New("not implemented")
}

func (c Client) LoadRecord(name string, password string) (record.Record, error) {
	req := recordRequest{
		EncoderVersion: record_v3.VERSION,
		Name:           name,
		Password:       password,
	}

	if _, err := c.Write([]byte{REQUEST_LOAD_RECORD}); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return nil, err
	}

	if err := checkResponse(c); err != nil {
		return nil, err
	}

	//TODO: fix
	r, err := record_v3.Encoder{}.DecodeRecord(c, "")
	if err != nil {
		return nil, errors.Chain(err, "error decoding record from host")
	}

	return r, nil
}

func (h Host) handleLoadRecordRequest(conn io.ReadWriter) error {
	h.vault.Log.Println("[=] received load record request")
	req := recordRequest{}

	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return sendErrorResponse(conn, errors.Chain(err, "invalid load record request"))
	}

	e, err := record_encoder.Select(req.EncoderVersion)
	if err != nil {
		return sendErrorResponse(conn, err)
	}

	r, err := h.vault.LoadRecord(req.Name, req.Password)
	if err != nil {
		return sendErrorResponse(conn, err)
	}

	if _, err := conn.Write([]byte{STATUS_OK}); err != nil {
		return err
	}

	//TODO: fix
	return e.EncodeRecord(conn, "", r)
}
