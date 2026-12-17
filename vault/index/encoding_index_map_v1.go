package index

import (
	"encoding/binary"
	"io"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

const ENCODING_INDEX_MAP_V1 = 1

func (e Encoder) EncodeIndexMapV1(idx IndexMap) error {
	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, uint16(len(idx)))

	if _, err := e.writer.Write(header); err != nil {
		return err
	}

	for name, id := range idx {
		entry := make([]byte, 0, 2+16+len(name))
		binary.BigEndian.PutUint16(entry, uint16(len(id)+len(name)))

		entry = append(entry, id[:]...)
		entry = append(entry, []byte(name)...)

		if _, err := e.writer.Write(entry); err != nil {
			return err
		}
	}
	return nil
}

func (d Decoder) DecodeIndexMapV1() (IndexMap, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, header); err != nil {
		return nil, err
	}

	entryCount := binary.BigEndian.Uint16(header)
	idx := IndexMap{}

	for i := range entryCount {
		length := make([]byte, 2)
		if _, err := io.ReadFull(d.reader, header); err != nil {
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
