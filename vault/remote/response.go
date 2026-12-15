package remote

import (
	"encoding/json"
	"fmt"
	"io"
)

const (
	STATUS_OK  = iota
	STATUS_ERR = iota
)

type errorResponse struct {
	Msg string `json:"msg"`
}

func checkResponse(res io.Reader) error {
	status := []byte{0}
	if _, err := res.Read(status); err != nil {
		return err
	}

	switch status[0] {
	case STATUS_OK:
		return nil
	case STATUS_ERR:
		return readErrorResponse(res)
	default:
		return fmt.Errorf("invalid status %d", status[0])
	}
}

func sendErrorResponse(res io.Writer, err error) error {
	if _, err := res.Write([]byte{STATUS_ERR}); err != nil {
		return err
	}
	return json.NewEncoder(res).Encode(
		errorResponse{Msg: err.Error()},
	)
}

func readErrorResponse(res io.Reader) error {
	err := errorResponse{}
	if err := json.NewDecoder(res).Decode(&err); err != nil {
		return err
	}
	return fmt.Errorf("host: %s", err.Msg)
}
