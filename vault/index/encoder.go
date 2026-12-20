package index

import (
	"bytes"
	"encoding/binary"
	"io"
)

type encoderFunc func(idx IndexMap) error

type Encoder struct {
	writer io.Writer
	buffer bytes.Buffer
}

func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{writer: w}
}

func (e *Encoder) Encode(idx IndexMap) error {
	id, encode := e.selectEncoder()

	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, id)

	e.buffer.Write(bytes)
	return encode(idx)
}

func (e *Encoder) selectEncoder() (uint16, encoderFunc) {
	return ENCODING_INDEX_MAP_V1, e.EncodeIndexMapV1
}

func (e *Encoder) flushBuffer() error {
	_, err := e.buffer.WriteTo(e.writer)
	return err
}
