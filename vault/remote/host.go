package remote

import (
	"io"
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
)

const (
	REQUEST_SEARCH      = iota
	REQUEST_LOAD_RECORD = iota
)

type Host struct {
	vault vault.Vault
}

func NewHost(v vault.Vault) Host {
	return Host{
		vault: v,
	}
}

func (h Host) Handle(conn io.ReadWriter) error {
	route := []byte{0}

	for {
		if _, err := conn.Read(route); err != nil {
			return nil // quit
		}

		switch route[0] {
		case REQUEST_SEARCH:
			return h.handleSearchRequest(conn)
		case REQUEST_LOAD_RECORD:
			return h.handleLoadRecordRequest(conn)
		default:
			return sendErrorResponse(conn, errors.Format("invalid request %d", route[0]))
		}
	}
}
