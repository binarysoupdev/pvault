package encoder

import (
	"errors"
	"pvault/vault/record"
	v1 "pvault/vault/record/encoder/legacy/v1"
	v2 "pvault/vault/record/encoder/legacy/v2"
	v3 "pvault/vault/record/encoder/v3"
)

func Select(version uint) (record.Encoder, error) {
	switch version {
	case 1:
		return v1.Encoder{}, nil
	case 2:
		return v2.Encoder{}, nil
	case 3:
		return v3.Encoder{}, nil
	default:
		return nil, errors.New("unsupported record encoder")
	}
}
