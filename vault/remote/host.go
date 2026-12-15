package remote

import (
	"io"
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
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
	for {
		if err := h.router(conn); err != nil {
			sendErrorResponse(conn, err)
			return err
		}
	}
}

func (h Host) router(conn io.ReadWriter) error {
	route := []byte{0}
	if _, err := conn.Read(route); err != nil {
		return errors.New("connection terminated")
	}

	switch route[0] {
	case REQUEST_SEARCH:
		style.Info.Println("[=] received search request")
		return h.handleSearchRequest(conn)
	case REQUEST_LOAD_RECORD:
		style.Info.Println("[=] received load record request")
		return h.handleLoadRecordRequest(conn)
	default:
		return errors.Format("invalid request %d", route[0])
	}
}
