package record

import (
	"github.com/google/uuid"
)

const LEGACY_ID = 1

type Legacy struct {
	ID   uuid.UUID
	Name string

	Password      string   `json:"password"`
	Username      string   `json:"username"`
	URL           string   `json:"url"`
	RecoveryCodes []string `json:"recovery_codes"`
}

func (r Legacy) GetVersion() int {
	return LEGACY_ID
}

func (r Legacy) GetID() uuid.UUID {
	return r.ID
}

func (r Legacy) GetName() string {
	return r.Name
}

func (r Legacy) Upgrade() Password {
	other := map[string]any{}

	if r.URL != "" {
		other["url"] = r.URL
	}
	if len(r.RecoveryCodes) > 0 {
		other["recovery_codes"] = r.RecoveryCodes
	}

	return Password{
		ID:       r.ID,
		Name:     r.Name,
		Username: r.Username,
		Password: r.Password,
		Other:    other,
	}
}
