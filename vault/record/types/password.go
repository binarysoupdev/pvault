package types

import (
	"github.com/google/uuid"
)

const PASSWORD_RECORD = 2

type PasswordRecord struct {
	ID       uuid.UUID      `json:"id"`
	Name     string         `json:"name"`
	Username string         `json:"username"`
	Password string         `json:"password"`
	Other    map[string]any `json:"other"`
}

func NewPasswordRecord(name string) PasswordRecord {
	return PasswordRecord{
		ID:    uuid.New(),
		Name:  name,
		Other: map[string]interface{}{},
	}
}

func (r PasswordRecord) GetID() uuid.UUID {
	return r.ID
}

func (r PasswordRecord) GetName() string {
	return r.Name
}

func (r PasswordRecord) Copy() string {
	return r.Password
}
