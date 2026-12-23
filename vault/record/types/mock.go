package types

import (
	"github.com/google/uuid"
)

type Mock struct{}

func (m Mock) GetID() uuid.UUID {
	return uuid.Max
}

func (m Mock) GetName() string {
	return "mock"
}

func (m Mock) Copy() string {
	return ""
}
