package remote

import (
	"encoding/json"
	"io"
	"pvault/vault/record"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

type recordRequest struct {
	Name     string
	Password string
}

func (Client) ValidateRecord(r record.Record) error {
	return errors.New("not implemented")
}

func (Client) SaveRecord(r record.Record, password record.PasswordFunc) error {
	return errors.New("not implemented")
}

func (Client) DeleteRecord(name string) (uuid.UUID, error) {
	return uuid.Nil, errors.New("not implemented")
}

func (c Client) LoadRecord(name string, password record.PasswordFunc) (record.Record, error) {
	req := recordRequest{
		Name:     name,
		Password: password(), // TODO: request password later?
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

	//TODO: create new decoder that can read from stream
	return nil, sendErrorResponse(c, errors.New("not implemented"))
}

func (h Host) handleLoadRecordRequest(conn io.ReadWriter) error {
	h.vault.Log.Println("[=] received load record request")
	req := recordRequest{}

	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return sendErrorResponse(conn, errors.Chain(err, "invalid load record request"))
	}

	// TODO: get password from request
	_, err := h.vault.LoadRecord(req.Name, func() string { return req.Password })
	if err != nil {
		return sendErrorResponse(conn, err)
	}

	if _, err := conn.Write([]byte{STATUS_OK}); err != nil {
		return err
	}

	//TODO: create new encoder that can write to stream
	return sendErrorResponse(conn, errors.New("not implemented"))
}
