package record

import (
	"encoding/json"
	"io"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-extensions/errors"
)

const ENCODING_RECORD_V1 = 2

func (e *Encoder) EncodeRecordV1(r types.PasswordRecord, password PasswordFunc) error {
	if password == nil {
		return errors.New("password required but not provided")
	}

	crypt, salt := crypt.NewFromPassword(password())
	e.buffer.Write(salt)

	plaintext, err := json.Marshal(r)
	if err != nil {
		return err
	}
	e.buffer.Write(crypt.Encrypt(plaintext))

	return e.flushBuffer()
}

func (d Decoder) DecodeRecordV1(password PasswordFunc) (*types.PasswordRecord, error) {
	if password == nil {
		return nil, errors.New("password required but not provided")
	}

	salt := make([]byte, crypt.SALT_SIZE)
	if _, err := io.ReadFull(d.reader, salt); err != nil {
		return nil, err
	}
	crypt := crypt.LoadFromPassword(password(), salt)

	ciphertext, err := io.ReadAll(d.reader)
	if err != nil {
		return nil, err
	}

	plaintext, err := crypt.Decrypt(ciphertext)
	if err != nil {
		return nil, err
	}

	r := &types.PasswordRecord{}
	return r, json.Unmarshal(plaintext, r)
}
