package net

import (
	crypt_net "github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

const (
	RES_OK    = 0
	RES_ERROR = 1
)

func WriteResponseOK(c *crypt_net.Conn) error {
	if err := c.WriteMessage([]byte{RES_OK}); err != nil {
		return errors.Chain(err, "error sending OK status")
	}
	return nil
}

func WriteErrorResponse(c *crypt_net.Conn, err error) error {
	if err := c.WriteMessage([]byte{RES_ERROR}); err != nil {
		return errors.Chain(err, "error sending ERROR status")
	}
	if err := c.WriteMessage([]byte(err.Error())); err != nil {
		return errors.Chain(err, "error sending ERROR response")
	}
	return nil
}

func WriteJSONResponse[T any](c *crypt_net.Conn, res T) error {
	bytes, _ := json.Marshal(res)

	if err := WriteResponseOK(c); err != nil {
		return err
	}
	return c.WriteMessage(bytes)
}

func ReadResponse(c *crypt_net.Conn) error {
	status, err := c.ReadMessage()
	if err != nil {
		return errors.Chain(err, "error reading response status")
	}

	if len(status) != 1 { // TODO: make 2 bytes
		return errors.New("invalid status")
	}

	switch status[0] {
	case RES_OK:
		return nil
	case RES_ERROR:
		msg, err := c.ReadMessage()
		if err != nil {
			return errors.Chain(err, "error reading error message")
		}
		return errors.Format("server: %s", msg)
	default:
		return errors.New("invalid status")
	}
}

func ReadDataResponse[T any](c *crypt_net.Conn) (T, error) {
	var res T

	if err := ReadResponse(c); err != nil {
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
