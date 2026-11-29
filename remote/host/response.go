package host

import (
	"github.com/binarysoupdev/cryptool/net/conn"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

const (
	RES_OK  = 0
	RES_ERR = 1
)

func sendResponseOK(c *conn.Conn) error {
	if err := c.SendMessage([]byte{RES_OK}); err != nil {
		return errors.Chain(err, "error sending OK response status")
	}
	return nil
}

func sendResponseError(c *conn.Conn, msg string) error {
	if err := c.SendMessage([]byte{RES_ERR}); err != nil {
		return errors.Chain(err, "error sending ERR response status")
	}
	if err := c.SendMessage([]byte(msg)); err != nil {
		return errors.Chain(err, "error sending ERR response message")
	}
	return nil
}

func sendResponseInternalServerError(c *conn.Conn) error {
	return sendResponseError(c, "internal server error")
}

func sendJSONResponse[T any](c *conn.Conn, res T) error {
	bytes, err := json.Marshal(res)
	if err != nil {
		return errors.Chain(err, "error marshaling response body")
	}

	if err := sendResponseOK(c); err != nil {
		return err
	}
	if err := c.SendMessage(bytes); err != nil {
		return errors.Chain(err, "error sending response body")
	}
	return nil
}
