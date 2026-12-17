package index

import (
	"encoding/binary"
	"io"
)

type encoderFunc func(idx IndexMap) error

type Encoder struct {
	writer io.Writer
}

func NewEncoder(w io.Writer) Encoder {
	return Encoder{writer: w}
}

func (e Encoder) Encode(idx IndexMap) error {
	id, encode := e.selectEncoder()

	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, id)

	if _, err := e.writer.Write(header); err != nil {
		return err
	}

	return encode(idx)
}

func (e Encoder) selectEncoder() (uint16, encoderFunc) {
	return ENCODING_INDEX_MAP_V1, e.EncodeIndexMapV1
}
