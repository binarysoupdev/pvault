package types

import (
	"github.com/google/uuid"
)

const LEGACY_RECORD = 1

type LegacyRecord struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Password      string    `json:"password"`
	Username      string    `json:"username"`
	URL           string    `json:"url"`
	RecoveryCodes []string  `json:"recovery_codes"`
}

func NewLegacyRecord(name string) LegacyRecord {
	return LegacyRecord{
		ID:   uuid.New(),
		Name: name,
	}
}

func (r LegacyRecord) GetID() uuid.UUID {
	return r.ID
}

func (r LegacyRecord) GetName() string {
	return r.Name
}

func (r LegacyRecord) Copy() string {
	return r.Password
}

func (r LegacyRecord) Upgrade() *PasswordRecord {
	other := map[string]any{}

	if r.URL != "" {
		other["url"] = r.URL
	}
	if len(r.RecoveryCodes) > 0 {
		other["recovery_codes"] = r.RecoveryCodes
	}

	return &PasswordRecord{
		ID:       r.ID,
		Name:     r.Name,
		Username: r.Username,
		Password: r.Password,
		Other:    other,
	}
}
