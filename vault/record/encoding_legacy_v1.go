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

func (e Encoder) EncodeLegacyV1(r types.LegacyRecord, password PasswordFunc) error {
	if password == nil {
		return errors.New("password required but not provided")
	}

	header := make([]byte, 0, 2+16+len(r.Name)+crypt.SALT_SIZE)
	binary.BigEndian.PutUint16(header, uint16(len(r.Name)))

	header = append(header, r.ID[:]...)
	header = append(header, []byte(r.Name)...)

	crypt, salt := crypt.NewFromPassword(password())
	header = append(header, salt...)

	plaintext, err := json.Marshal(r)
	if err != nil {
		return err
	}

	_, err = e.writer.Write(crypt.EncryptAppend(header, plaintext))
	return err
}

func (d Decoder) DecodeLegacyV1(password PasswordFunc) (types.LegacyRecord, error) {
	var r types.LegacyRecord

	if password == nil {
		return r, errors.New("password required but not provided")
	}

	length := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, length); err != nil {
		return r, err
	}

	id := make([]byte, 16)
	if _, err := io.ReadFull(d.reader, id); err != nil {
		return r, err
	}
	r.ID = uuid.UUID(id)

	name := make([]byte, int(binary.BigEndian.Uint16(length)))
	if _, err := io.ReadFull(d.reader, name); err != nil {
		return r, err
	}
	r.Name = string(name)

	salt := make([]byte, crypt.SALT_SIZE)
	if _, err := io.ReadFull(d.reader, salt); err != nil {
		return r, err
	}
	crypt := crypt.LoadFromPassword(password(), salt)

	ciphertext, err := io.ReadAll(d.reader)
	if err != nil {
		return r, err
	}

	plaintext, err := crypt.Decrypt(ciphertext)
	if err != nil {
		return r, err
	}

	err = json.Unmarshal(plaintext, &r)
	return r, err
}
