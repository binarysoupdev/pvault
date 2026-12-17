package record

import (
	"github.com/google/uuid"
)

type Mock struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`

	Version int
}

func NewMock(name string) Mock {
	return Mock{
		ID:   uuid.New(),
		Name: name,
	}
}

func (m Mock) GetType() int {
	return m.Version
}

func (m Mock) GetID() uuid.UUID {
	return m.ID
}

func (m Mock) GetName() string {
	return m.Name
}
