package remote_flow

import (
	"encoding/json"
	"fmt"
)

func (v Vault) checkResponse() error {
	status := []byte{0}
	if _, err := v.Read(status); err != nil {
		return err
	}

	switch status[0] {
	case 0: // OK
		return nil
	case 1: // ERROR
		return v.readErrorResponse()
	default:
		return fmt.Errorf("invalid status %d", status[0])
	}
}

func (v Vault) readErrorResponse() error {
	type Error struct {
		Msg string `json:"msg"`
	}

	err := Error{}
	if err := json.NewDecoder(v).Decode(&err); err != nil {
		return err
	}
	return fmt.Errorf("host: %s", err.Msg)
}
