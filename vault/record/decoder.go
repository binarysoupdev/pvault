package record

import (
	"encoding/binary"
	"io"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/go-extensions/errors"
)

type Decoder struct {
	reader io.Reader
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{reader: r}
}

func (d Decoder) Decode(password func() string) (Record, error) {
	id := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, id); err != nil {
		return nil, err
	}

	switch binary.BigEndian.Uint16(id) {
	case ENCODING_LEGACY_V1:
		return d.DecodeLegacyV1(password)
	case ENCODING_RECORD_V1:
		return d.DecodeRecordV1(password)
	case ENCODING_RECORD_V2:
		return d.DecodeRecordV2(password)
	default:
		return nil, errors.Format("unknown encoding id %d", binary.BigEndian.Uint16(id))
	}
}

func (d Decoder) selectRecordType(id uint16) (Record, error) {
	switch id {
	case types.LEGACY_RECORD:
		return &types.LegacyRecord{}, nil
	case types.PASSWORD_RECORD:
		return &types.PasswordRecord{}, nil
	default:
		return nil, errors.Format("unknown record type %d", id)
	}
}
