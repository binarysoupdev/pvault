package index

import (
	"encoding/binary"
	"io"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

const ENCODING_INDEX_MAP_V1 = 1

func (e *Encoder) EncodeIndexMapV1(idx IndexMap) error {
	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, uint16(len(idx)))
	e.buffer.Write(bytes)

	for name, id := range idx {
		bytes := make([]byte, 2)
		binary.BigEndian.PutUint16(bytes, uint16(16+len(name)))

		e.buffer.Write(bytes)
		e.buffer.Write(id[:])
		e.buffer.Write([]byte(name))
	}

	return e.flushBuffer()
}

func (d Decoder) DecodeIndexMapV1() (IndexMap, error) {
	entryCount := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, entryCount); err != nil {
		return nil, err
	}

	idx := IndexMap{}

	for i := range binary.BigEndian.Uint16(entryCount) {
		length := make([]byte, 2)
		if _, err := io.ReadFull(d.reader, length); err != nil {
			return nil, err
		}

		entry := make([]byte, binary.BigEndian.Uint16(length))
		if _, err := io.ReadFull(d.reader, entry); err != nil {
			return nil, err
		}

		if len(entry) < 17 {
			return nil, errors.Format("entry %d too short", i)
		}

		idx[string(entry[16:])] = uuid.UUID(entry[:16])
	}

	return idx, nil
}
