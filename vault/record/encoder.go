package record

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"pvault/vault/record/types"
)

type PasswordFunc func() string
type encoderFunc func(r Record, password PasswordFunc) error

type Encoder struct {
	writer io.Writer
	buffer bytes.Buffer
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{writer: w}
}

func (e *Encoder) Encode(r Record, password PasswordFunc) error {
	id, encode := e.selectEncoder(r)

	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, id)

	e.buffer.Write(bytes)
	return encode(r, password)
}

func (e *Encoder) selectEncoder(_ Record) (uint16, encoderFunc) {
	return ENCODING_RECORD_V2, e.EncodeRecordV2
}

func (Encoder) selectRecordType(r Record) (uint16, error) {
	switch r.(type) {
	case types.LegacyRecord, *types.LegacyRecord:
		return types.LEGACY_RECORD, nil
	case types.PasswordRecord, *types.PasswordRecord:
		return types.PASSWORD_RECORD, nil
	default:
		return 0, errors.New("unsupported record type")
	}
}

func (e *Encoder) flushBuffer() error {
	_, err := e.buffer.WriteTo(e.writer)
	return err
}
