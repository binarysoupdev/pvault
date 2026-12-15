package remote_flow

import (
	"encoding/json"
	"fmt"
	"io"
)

func checkResponse(res io.Reader) error {
	status := []byte{0}
	if _, err := res.Read(status); err != nil {
		return err
	}

	switch status[0] {
	case 0: // OK
		return nil
	case 1: // ERROR
		return readErrorResponse(res)
	default:
		return fmt.Errorf("invalid status %d", status[0])
	}
}

func readErrorResponse(res io.Reader) error {
	type Error struct {
		Msg string `json:"msg"`
	}

	err := Error{}
	if err := json.NewDecoder(res).Decode(&err); err != nil {
		return err
	}
	return fmt.Errorf("host: %s", err.Msg)
}
