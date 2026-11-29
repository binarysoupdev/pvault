package host

import (
	"encoding/binary"

	"github.com/binarysoupdev/cryptool/net/conn"
	"github.com/binarysoupdev/go-extensions/errors"
)

const (
	REQ_SEARCH      = iota
	REQ_LOAD_RECORD = iota
)

func (h Host) Handle(_ int, c *conn.Conn) error {
	for {
		if err := h.handle(c); err != nil {
			return err
		}
	}
}

func (h Host) handle(c *conn.Conn) error {
	reqType, err := c.ReadMessage()
	if err != nil {
		return errors.Chain(err, "error reading request type")
	}

	if len(reqType) < 2 {
		sendResponseError(c, "request type too short")
		return errors.Format("request type [%d] too short", len(reqType))
	}

	//TODO: add terminate request
	t := binary.BigEndian.Uint16(reqType)
	switch t {
	case REQ_SEARCH:
		return h.handleSearch(c)
	case REQ_LOAD_RECORD:
		return h.handleLoadRecord(c)
	default:
		sendResponseError(c, "invalid request type")
		return errors.Format("invalid request type \"%d\"", t)
	}
}
