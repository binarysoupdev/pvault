package record

import (
	"encoding/binary"
	"io"
	"pvault/vault/record/types"
)

type PasswordFunc func() string
type encoderFunc func(r Record, password PasswordFunc) error

type Encoder struct {
	writer io.Writer
}

func NewEncoder(w io.Writer) Encoder {
	return Encoder{writer: w}
}

func (e Encoder) Encode(r Record, password PasswordFunc) error {
	id, encode := e.selectEncoder(r)

	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, id)

	if _, err := e.writer.Write(header); err != nil {
		return err
	}

	return encode(r, password)
}

func (e Encoder) selectEncoder(r Record) (uint16, encoderFunc) {
	switch v := r.(type) {
	case types.LegacyRecord:
		return ENCODING_LEGACY_V1, func(_ Record, password PasswordFunc) error {
			return e.EncodeLegacyV1(v, password)
		}
	default:
		return ENCODING_RECORD_V1, e.EncodeRecordV1
	}
}
