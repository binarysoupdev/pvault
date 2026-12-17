package record

import (
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

type Record interface {
	GetID() uuid.UUID
	GetName() string
}

func Validate(r Record) error {
	errs := errors.Errors{}

	if r.GetID() == uuid.Nil {
		errs.AddNew("id cannot be nil (all zeroes)")
	}

	if r.GetName() == "" {
		errs.AddNew("name cannot be empty")
	}

	return errs.Collapse(", ")
}
