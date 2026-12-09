package vault

import (
	"encoding/binary"

	"github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
)

const (
	REQ_QUIT        = iota
	REQ_SEARCH      = iota
	REQ_LOAD_RECORD = iota
)

func (v Vault) HandleRequest(c net.Conn) error {
	req, err := readRequestType(c)
	if err != nil {
		return err
	}

	switch req {
	case REQ_QUIT:
		return errors.New("connection terminated")
	case REQ_SEARCH:
		return v.HandleSearchRequest(c)
	case REQ_LOAD_RECORD:
		return v.HandleLoadRecordRequest(c)
	default:
		return c.SendResultError(errors.Format("invalid request type \"%d\"", req))
	}
}

func readRequestType(c net.Conn) (uint16, error) {
	req, err := c.ReadMessage()
	if err != nil {
		return REQ_QUIT, nil
	}

	if len(req) < 2 {
		return 0, c.SendResultError(errors.Format("request type too short (len %d)", len(req)))
	}
	return binary.BigEndian.Uint16(req), nil
}

//=========================================

func readRequestBody(c net.Conn) ([]byte, error) {
	body, err := c.ReadMessage()
	if err != nil {
		return nil, errors.Chain(err, "error reading request body")
	}
	return body, nil
}
