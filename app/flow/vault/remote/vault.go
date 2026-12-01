package remote_flow

import (
	"encoding/binary"

	crypt_net "github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

type Vault struct {
	*crypt_net.Conn
}

func (v Vault) Close() error {
	return v.Conn.Close()
}

//=======================================================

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
