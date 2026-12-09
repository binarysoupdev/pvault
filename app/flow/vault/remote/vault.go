package remote_flow

import (
	"encoding/binary"

	"github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/json"
)

type Vault struct {
	conn net.Conn
}

func (v Vault) Close() error {
	return v.conn.Close()
}

//=======================================================

func writeRequest[T any](c net.Conn, reqType uint16, req T) error {
	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, reqType)

	if err := c.WriteMessage(bytes); err != nil {
		return err
	}

	bytes, err := json.Marshal(req)
	if err != nil {
		return err
	}
	return c.WriteMessage(bytes)
}
