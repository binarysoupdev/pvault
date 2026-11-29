package host

import (
	"pvault/vault/record"
	record_v3 "pvault/vault/record/encoder/v3"

	"github.com/binarysoupdev/cryptool/net/conn"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type RecordRequest struct {
	EncoderVersion uint
	Name           string
	Password       string
}

func (h Host) selectRecordEncoder(version uint) (record.Encoder, error) {
	switch version {
	case 3:
		return record_v3.Encoder{}, nil
	default:
		return nil, errors.New("unsupported record encoder")
	}
}

func (h Host) handleLoadRecord(c *conn.Conn) error {
	style.Info.Println("[=] received LOAD RECORD request")

	req, err := parseRequest[RecordRequest](c)
	if err != nil {
		sendResponseError(c, "invalid record request")
		return errors.Chain(err, "error parsing record request")
	}

	e, err := h.selectRecordEncoder(req.EncoderVersion)
	if err != nil {
		sendResponseError(c, "invalid record encoder version")
		return err
	}

	r, err := h.Vault.LoadRecord(req.Name, req.Password)
	if err != nil {
		sendResponseError(c, "error loading record")
		return err
	}
	style.Info.Printf("[=] loaded record %s for name \"%s\"\n", r.GetID().String(), req.Name)

	if err := sendResponseOK(c); err != nil {
		return err
	}
	if err := e.EncodeRecord(c, "", r); err != nil {
		return errors.Chain(err, "error encoding record response")
	}

	return nil
}
