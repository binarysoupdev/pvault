package host

import (
	"github.com/binarysoupdev/cryptool/net/conn"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

func parseRequest[T any](c *conn.Conn) (T, error) {
	var req T

	bytes, err := c.ReadMessage()
	if err != nil {
		return req, errors.Chain(err, "error reading request body")
	}

	req, err = json.Unmarshal[T](bytes)
	if err != nil {
		return req, errors.Chain(err, "error unmarshaling request body")
	}

	return req, nil
}
