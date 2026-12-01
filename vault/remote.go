package vault

import (
	"encoding/binary"
	"pvault/net"

	crypt_net "github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
)

const (
	REQ_QUIT        = iota
	REQ_SEARCH      = iota
	REQ_LOAD_RECORD = iota
)

func (v Vault) HandleRequest(c *crypt_net.Conn) error {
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
		return net.WriteErrorResponse(c, errors.Format("invalid request type \"%d\"", req))
	}
}

func readRequestType(c *crypt_net.Conn) (uint16, error) {
	req, err := c.ReadMessage()
	if err != nil {
		return REQ_QUIT, nil
	}

	if len(req) < 2 {
		return 0, net.WriteErrorResponse(c, errors.Format("request type too short (len %d)", len(req)))
	}
	return binary.BigEndian.Uint16(req), nil
}

//=========================================

func readRequestBody(c *crypt_net.Conn) ([]byte, error) {
	body, err := c.ReadMessage()
	if err != nil {
		return nil, errors.Chain(err, "error reading request body")
	}
	return body, nil
}
