package client

import (
	"pvault/remote/host"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

func (v VaultClient) checkResponse() error {
	status, err := v.ReadMessage()
	if err != nil {
		return errors.Chain(err, "error reading response status")
	}

	if len(status) != 1 {
		return errors.New("invalid status")
	}

	switch status[0] {
	case host.RES_OK:
		return nil
	case host.RES_ERR:
		msg, err := v.ReadMessage()
		if err != nil {
			return errors.Chain(err, "error reading error message")
		}
		return errors.Format("host: %s", msg)
	default:
		return errors.New("invalid status")
	}
}

func readDataResponse[T any](v VaultClient) (T, error) {
	var res T

	if err := v.checkResponse(); err != nil {
		return res, err
	}

	bytes, err := v.ReadMessage()
	if err != nil {
		return res, errors.Chain(err, "error reading response body")
	}

	res, err = json.Unmarshal[T](bytes)
	if err != nil {
		return res, errors.Chain(err, "error unmarshaling response body")
	}

	return res, nil
}
