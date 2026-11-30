package remote_flow

import (
	"encoding/binary"
	"pvault/vault"

	crypt_net "github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

type Client struct {
	crypt_net.Client
}

func (c Client) Close() error {
	return c.Client.Close()
}

//=======================================================

func readResponse(c *crypt_net.Conn) error {
	status, err := c.ReadMessage()
	if err != nil {
		return errors.Chain(err, "error reading response status")
	}

	if len(status) != 1 { // TODO: make 2 bytes
		return errors.New("invalid status")
	}

	switch status[0] {
	case vault.RES_OK:
		return nil
	case vault.RES_ERROR:
		msg, err := c.ReadMessage()
		if err != nil {
			return errors.Chain(err, "error reading error message")
		}
		return errors.Format("(from host) %s", msg)
	default:
		return errors.New("invalid status")
	}
}

func readDataResponse[T any](c *crypt_net.Conn) (T, error) {
	var res T

	if err := readResponse(c); err != nil {
		return res, err
	}

	bytes, err := c.ReadMessage()
	if err != nil {
		return res, errors.Chain(err, "error reading response body")
	}

	res, err = json.Unmarshal[T](bytes)
	if err != nil {
		return res, errors.Chain(err, "error unmarshaling response body")
	}

	return res, nil
}

func writeRequest[T any](c *crypt_net.Conn, reqType uint16, req T) error {
	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, reqType)

	if err := c.WriteMessage(bytes); err != nil {
		return errors.Chain(err, "error sending request type")
	}

	bytes, err := json.Marshal(req)
	if err != nil {
		return errors.Chain(err, "error marshaling request")
	}

	if err := c.WriteMessage(bytes); err != nil {
		return errors.Chain(err, "error sending request body")
	}

	return nil
}
