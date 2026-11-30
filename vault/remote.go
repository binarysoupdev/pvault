package vault

import (
	"encoding/binary"

	crypt_net "github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

const (
	REQ_QUIT        = iota
	REQ_SEARCH      = iota
	REQ_LOAD_RECORD = iota
)

const (
	RES_OK    = 0
	RES_ERROR = 1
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
		return writeErrorResponse(c, errors.Format("invalid request type \"%d\"", req))
	}
}

func readRequestType(c *crypt_net.Conn) (uint16, error) {
	req, err := c.ReadMessage()
	if err != nil {
		return REQ_QUIT, nil
	}

	if len(req) < 2 {
		return 0, writeErrorResponse(c, errors.Format("request type too short (len %d)", len(req)))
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

func writeResponseOK(c *crypt_net.Conn) error {
	if err := c.WriteMessage([]byte{RES_OK}); err != nil {
		return errors.Chain(err, "error sending OK status")
	}
	return nil
}

func writeErrorResponse(c *crypt_net.Conn, err error) error {
	if err := c.WriteMessage([]byte{RES_ERROR}); err != nil {
		return errors.Chain(err, "error sending ERROR status")
	}
	if err := c.WriteMessage([]byte(err.Error())); err != nil {
		return errors.Chain(err, "error sending ERROR response")
	}
	return nil
}

func writeJSONResponse[T any](c *crypt_net.Conn, res T) error {
	bytes, _ := json.Marshal(res)

	if err := writeResponseOK(c); err != nil {
		return err
	}
	return c.WriteMessage(bytes)
}
