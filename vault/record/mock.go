package record

import (
	"github.com/google/uuid"
)

type Mock struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func (m Mock) GetID() uuid.UUID {
	return m.ID
}

func (m Mock) GetName() string {
	return m.Name
}
