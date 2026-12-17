package encoder

import (
	"encoding/binary"
	"io"
	"pvault/vault/record"
)

type encoderFunc func(r record.Record, password func() string) error

type Encoder struct {
	writer io.Writer
}

func (e Encoder) Encode(r record.Record, password func() string) error {
	id, encode := e.selectEncoder(r, password)

	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, id)

	if _, err := e.writer.Write(header); err != nil {
		return err
	}

	return encode(r, password)
}

func (e Encoder) selectEncoder(r record.Record, password func() string) (uint16, encoderFunc) {
	switch v := r.(type) {
	case record.Legacy:
		return LEGACY_V1_ID, func(_ record.Record, password func() string) error {
			return e.EncodeLegacyV1(v, password)
		}
	default:
		return RECORD_V1_ID, e.EncodeRecordV1
	}
}
