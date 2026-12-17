package record

import (
	"encoding/json"
	"io"

	"github.com/binarysoupdev/cryptool/crypt"
)

const RECORD_V1_ID = 2

func (e Encoder) EncodeRecordV1(r Record, password func() string) error {
	crypt, salt := crypt.NewFromPassword(password())

	plaintext, err := json.Marshal(r)
	if err != nil {
		return err
	}

	_, err = e.writer.Write(crypt.EncryptAppend(salt, plaintext))
	return err
}

func (d Decoder) DecodeRecordV1(password func() string) (Record, error) {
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

	return d.decodePasswordRecord(plaintext)
}

func (d Decoder) decodePasswordRecord(bytes []byte) (Password, error) {
	var r Password
	return r, json.Unmarshal(bytes, &r)
}
