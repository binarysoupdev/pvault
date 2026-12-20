package record

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"pvault/vault/record/types"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/google/uuid"
)

const ENCODING_LEGACY_V1 = 1

func (e *Encoder) EncodeLegacyV1(r types.LegacyRecord, password PasswordFunc) error {
	if password == nil {
		return errors.New("password required but not provided")
	}

	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, uint16(len(r.Name)))

	e.buffer.Write(bytes)
	e.buffer.Write(r.ID[:])
	e.buffer.Write([]byte(r.Name))

	crypt, salt := crypt.NewFromPassword(password())
	e.buffer.Write(salt)

	plaintext, err := json.Marshal(r)
	if err != nil {
		return err
	}
	e.buffer.Write(crypt.Encrypt(plaintext))

	return e.flushBuffer()
}

func (d Decoder) DecodeLegacyV1(password PasswordFunc) (*types.LegacyRecord, error) {
	r := &types.LegacyRecord{}

	if password == nil {
		return nil, errors.New("password required but not provided")
	}

	length := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, length); err != nil {
		return nil, err
	}

	id := make([]byte, 16)
	if _, err := io.ReadFull(d.reader, id); err != nil {
		return nil, err
	}
	r.ID = uuid.UUID(id)

	name := make([]byte, int(binary.BigEndian.Uint16(length)))
	if _, err := io.ReadFull(d.reader, name); err != nil {
		return nil, err
	}
	r.Name = string(name)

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

	return r, json.Unmarshal(plaintext, r)
}
