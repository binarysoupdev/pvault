package encoder

import (
	"encoding/binary"
	"io"
	"pvault/vault/record"

	"github.com/binarysoupdev/go-extensions/errors"
)

type Decoder struct {
	reader io.Reader
}

func (d Decoder) Decode(password func() string) (record.Record, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, header); err != nil {
		return nil, err
	}
	id := binary.BigEndian.Uint16(header)

	switch id {
	case LEGACY_V1_ID:
		return d.DecodeLegacyV1(password)
	case RECORD_V1_ID:
		return d.DecodeRecordV1(password)
	default:
		return nil, errors.Format("unknown encoding id %d", id)
	}
}
