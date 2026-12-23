package vault

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"pvault/vault/record"
	"pvault/vault/record/types"

	"github.com/google/uuid"
)

func (v Vault) RecordPath(id uuid.UUID) string {
	return filepath.Join(v.Path, id.String())
}

func (v Vault) ValidateRecord(r record.Record) error {
	err := record.Validate(r)
	if err != nil {
		return fmt.Errorf("invalid record: %s", err)
	}

	existingId, ok := v.Map[r.GetName()]
	if ok && existingId != r.GetID() {
		return errors.New("invalid record: name already exists for a different record")
	}

	return nil
}

func (v Vault) SaveRecord(r record.Record, password record.PasswordFunc) error {
	if err := v.ValidateRecord(r); err != nil {
		return err
	}

	file, err := os.Create(v.RecordPath(r.GetID()))
	if err != nil {
		return err
	}
	defer file.Close()

	if err := record.NewEncoder(file).Encode(r, password); err != nil {
		v.Log.Printf("[x] save record failed for name \"%s\": %s\n", r.GetName(), err)
		return fmt.Errorf("error encoding record: %s", err)
	}

	existingName, ok := v.Map.FindName(r.GetID())
	if ok && existingName != r.GetName() {
		delete(v.Map, existingName)
	}
	v.Map[r.GetName()] = r.GetID()

	if err := v.SaveIndex(); err != nil {
		return err
	}

	v.Log.Printf("[+] saved vault record %s with name \"%s\"\n", r.GetID().String(), r.GetName())
	return nil
}

func (v Vault) LoadRecord(name string, password record.PasswordFunc) (record.Record, error) {
	id, ok := v.Map[name]
	if !ok {
		return nil, errors.New("name not found")
	}

	file, err := os.Open(v.RecordPath(id))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	r, err := record.NewDecoder(file).Decode(password)
	if err != nil {
		v.Log.Printf("[x] save record failed for name \"%s\": %s\n", name, err)
		return nil, fmt.Errorf("error decoding record: %s", err)
	}

	v.Log.Printf("[=] loaded vault record %s with name \"%s\"\n", id.String(), name)

	switch t := r.(type) {
	case *types.LegacyRecord:
		return t.Upgrade(), nil
	default:
		return r, nil
	}
}

func (v Vault) DeleteRecord(name string) (uuid.UUID, error) {
	id, ok := v.Map[name]
	if !ok {
		return uuid.Nil, errors.New("name not found")
	}

	if err := os.Remove(v.RecordPath(id)); err != nil {
		v.Log.Printf("[x] delete record failed for name \"%s\": %s\n", name, err)
		return uuid.Nil, fmt.Errorf("error deleting record: %s", err)
	}

	delete(v.Map, name)

	if err := v.SaveIndex(); err != nil {
		return id, err
	}

	v.Log.Printf("[-] deleted vault record %s with name \"%s\"\n", id.String(), name)
	return id, nil
}
