package vault

import (
	"encoding/json"
	"io"
	"pvault/vault/database"
	"pvault/vault/record"
	record_encoder "pvault/vault/record/encoder"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

func (v Vault) RecordPath(id uuid.UUID) string {
	return v.DatabaseEncoder.RecordPath(v.Path, id)
}

func (v Vault) ValidateRecord(r record.Record) error {
	err := record.Validate(r)
	if err != nil {
		return err
	}

	existingId, ok := v.Map[r.GetName()]
	if ok && existingId != r.GetID() {
		return errors.Format("name \"%s\" already exists for a different record", r.GetName())
	}

	return nil
}

func (v Vault) SaveRecord(r record.Record, password string) error {
	err := v.ValidateRecord(r)
	if err != nil {
		return errors.Chain(err, "error validating record")
	}

	err = database.SaveRecord(v.DatabaseEncoder, v.Path, r, password)
	if err != nil {
		v.Log.Printf("[x] save record failed for name \"%s\"\n  %s\n", r.GetName(), err)
		return errors.Chain(err, "error saving record")
	}

	existingName, ok := v.Map.FindName(r.GetID())
	if ok && existingName != r.GetName() {
		delete(v.Map, existingName)
	}
	v.Map[r.GetName()] = r.GetID()

	err = v.SaveIndex()
	if err != nil {
		return err
	}

	v.Log.Printf("[+] saved vault record %s with name \"%s\"\n", r.GetID().String(), r.GetName())
	return nil
}

func (v Vault) LoadRecord(name string, password string) (record.Record, error) {
	id, ok := v.Map[name]
	if !ok {
		return nil, errors.Format("name \"%s\" not found", name)
	}

	r, err := database.LoadRecord(v.DatabaseEncoder, v.Path, id, password)
	if err != nil {
		v.Log.Printf("[x] load record failed for name \"%s\"\n  %s\n", name, err)
		return nil, err
	}

	v.Log.Printf("[=] loaded vault record %s with name \"%s\"\n", id.String(), name)
	return r, nil
}

func (v Vault) DeleteRecord(name string) (uuid.UUID, error) {
	id, ok := v.Map[name]
	if !ok {
		return uuid.Nil, errors.Format("name \"%s\" not found", name)
	}

	err := database.DeleteRecord(v.DatabaseEncoder, v.Path, id)
	if err != nil {
		v.Log.Printf("[x] delete record failed for name \"%s\"\n  %s\n", name, err)
		return id, errors.Chain(err, "error deleting record")
	}

	delete(v.Map, name)

	err = v.SaveIndex()
	if err != nil {
		return id, err
	}

	v.Log.Printf("[-] deleted vault record %s with name \"%s\"\n", id.String(), name)
	return id, nil
}

//==========================================================

const REQUEST_LOAD_RECORD = 1

type RecordRequest struct {
	EncoderVersion uint
	Name           string
	Password       string
}

func (v Vault) HandleLoadRecordRequest(req io.Reader, res io.Writer) error {
	record := RecordRequest{}

	if err := json.NewDecoder(req).Decode(&record); err != nil {
		return errors.Chain(err, "invalid load record request")
	}

	e, err := record_encoder.Select(record.EncoderVersion)
	if err != nil {
		return err
	}

	r, err := v.LoadRecord(record.Name, record.Password)
	if err != nil {
		return err
	}

	if _, err := res.Write([]byte{0}); err != nil {
		return err
	}

	//TODO: fix
	return e.EncodeRecord(res, "", r)
}
