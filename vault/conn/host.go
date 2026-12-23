package conn

import (
	"io"
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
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

		if err := h.router(conn, route[0]); err != nil {
			return err
		}
	}
}

func (h Host) router(conn io.ReadWriter, route byte) error {
	switch route {
	case REQUEST_SEARCH_NAMES:
		return h.handleSearchNamesRequest(conn)
	case REQUEST_SEARCH_RECORDS:
		return h.handleSearchRecordsRequest(conn)
	case REQUEST_LOAD_RECORD:
		return h.handleLoadRecordRequest(conn)
	default:
		return sendErrorResponse(conn, errors.Format("invalid request %d", route))
	}
}
