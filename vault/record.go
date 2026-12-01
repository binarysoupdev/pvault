package vault

import (
	"pvault/net"
	"pvault/vault/database"
	"pvault/vault/record"
	record_encoder "pvault/vault/record/encoder"

	crypt_net "github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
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

//=======================================================

type RecordRequest struct {
	EncoderVersion uint
	Name           string
	Password       string
}

func (v Vault) HandleLoadRecordRequest(c *crypt_net.Conn) error {
	v.Log.Printf("[=] received load record request from \"%s\"\n", c.RemoteAddr())

	body, err := readRequestBody(c)
	if err != nil {
		return err
	}
	req, err := json.Unmarshal[RecordRequest](body)
	if err != nil {
		return net.WriteErrorResponse(c, errors.Chain(err, "invalid record request"))
	}

	e, err := record_encoder.Select(req.EncoderVersion)
	if err != nil {
		return net.WriteErrorResponse(c, err)
	}

	r, err := v.LoadRecord(req.Name, req.Password)
	if err != nil {
		return net.WriteErrorResponse(c, errors.Chain(err, "error loading record"))
	}

	if err := net.WriteResponseOK(c); err != nil {
		return err
	}
	if err := e.EncodeRecord(c, "", r); err != nil {
		return errors.Chain(err, "error encoding record response")
	}
	return nil
}
