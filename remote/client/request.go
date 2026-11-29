package client

import (
	"encoding/binary"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

func sendRequest[T any](v VaultClient, reqType uint16, req T) error {
	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, reqType)

	if err := v.SendMessage(bytes); err != nil {
		return errors.Chain(err, "error sending request type")
	}

	bytes, err := json.Marshal(req)
	if err != nil {
		return errors.Chain(err, "error marshaling request")
	}

	if err := v.SendMessage(bytes); err != nil {
		return errors.Chain(err, "error sending request body")
	}

	return nil
}
