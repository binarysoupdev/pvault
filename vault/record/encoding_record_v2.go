package record

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"

	"github.com/binarysoupdev/cryptool/crypt"
)

const ENCODING_RECORD_V2 = 3

func (e *Encoder) EncodeRecordV2(r Record, password PasswordFunc) error {
	id, err := e.selectRecordType(r)
	if err != nil {
		return err
	}

	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, id)

	e.buffer.Write(bytes)
	if err := e.encodeJSON(r, password); err != nil {
		return err
	}

	return e.flushBuffer()
}

func (e *Encoder) encodeJSON(r Record, password PasswordFunc) error {
	if password == nil {
		e.buffer.Write([]byte{0})
		return json.NewEncoder(&e.buffer).Encode(r)
	}

	crypt, salt := crypt.NewFromPassword(password())

	e.buffer.Write([]byte{1})
	e.buffer.Write(salt)
	return json.NewEncoder(crypt.NewEncoder(&e.buffer)).Encode(r)
}

func (d Decoder) DecodeRecordV2(password PasswordFunc) (Record, error) {
	id := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, id); err != nil {
		return nil, err
	}

	r, err := d.selectRecordType(binary.BigEndian.Uint16(id))
	if err != nil {
		return nil, err
	}

	if err := d.decodeJSON(r, password); err != nil {
		return nil, err
	}
	return r, nil
}

func (d Decoder) decodeJSON(r Record, password PasswordFunc) error {
	encrypted := []byte{0}
	if _, err := d.reader.Read(encrypted); err != nil {
		return err
	}

	if encrypted[0] == 0 {
		return json.NewDecoder(d.reader).Decode(r)
	}

	if password == nil {
		return errors.New("password required but not provided")
	}

	salt := make([]byte, crypt.SALT_SIZE)
	if _, err := io.ReadFull(d.reader, salt); err != nil {
		return err
	}

	crypt := crypt.LoadFromPassword(password(), salt)
	return json.NewDecoder(crypt.NewDecoder(d.reader)).Decode(r)
}
