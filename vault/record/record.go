package record

import (
	"errors"

	"github.com/google/uuid"
)

type Record interface {
	GetID() uuid.UUID
	GetName() string

	Copy() string
}

func Validate(r Record) error {
	if r == nil {
		return errors.New("record is nil")
	}

	if r.GetID() == uuid.Nil {
		return errors.New("id cannot be nil (all zeroes)")
	}

	if r.GetName() == "" {
		return errors.New("name cannot be empty")
	}

	return nil
}
