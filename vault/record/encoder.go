package record

import (
	"encoding/binary"
	"io"
)

type encoderFunc func(r Record, password func() string) error

type Encoder struct {
	writer io.Writer
}

func NewEncoder(w io.Writer) Encoder {
	return Encoder{writer: w}
}

func (e Encoder) Encode(r Record, password func() string) error {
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
	case Legacy:
		return LEGACY_V1_ID, func(_ Record, password func() string) error {
			return e.EncodeLegacyV1(v, password)
		}
	default:
		return RECORD_V1_ID, e.EncodeRecordV1
	}
}
