package record

import (
	"github.com/google/uuid"
)

const PASSWORD_ID = 2

type Password struct {
	ID       uuid.UUID      `json:"id"`
	Name     string         `json:"name"`
	Username string         `json:"username"`
	Password string         `json:"password"`
	Other    map[string]any `json:"other"`
}

func NewEmptyRecord(name string) Record {
	return Password{
		ID:       uuid.New(),
		Name:     name,
		Username: "",
		Password: "",
		Other:    map[string]interface{}{},
	}
}

func (r Password) GetType() int {
	return PASSWORD_ID
}

func (r Password) GetID() uuid.UUID {
	return r.ID
}

func (r Password) GetName() string {
	return r.Name
}

func (r Password) Upgrade() Record {
	return r
}
