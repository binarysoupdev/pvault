package record_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"pvault/vault/record"
	"pvault/vault/record/types"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeLegacyEncoding(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD := func() string { return "Password123!" }
	RECORD := types.LegacyRecord{
		ID: uuid.New(),
	}

	id := make([]byte, 2)
	binary.BigEndian.PutUint16(id, record.ENCODING_LEGACY)
	buffer.Write(id)

	err := record.NewEncoder(buffer).EncodeLegacy(RECORD, PASSWORD)
	require.NoError(t, err)

	//-- act
	res, err := record.NewDecoder(buffer).Decode(PASSWORD)

	//-- assert
	require.NoError(t, err)
	assert.Equal(t, &RECORD, res)
}

func TestDecodeRecordV1Encoding(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD := func() string { return "Password123!" }
	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	id := make([]byte, 2)
	binary.BigEndian.PutUint16(id, record.ENCODING_RECORD_V1)
	buffer.Write(id)

	err := record.NewEncoder(buffer).EncodeRecordV1(RECORD, PASSWORD)
	require.NoError(t, err)

	//-- act
	res, err := record.NewDecoder(buffer).Decode(PASSWORD)

	//-- assert
	require.NoError(t, err)
	assert.Equal(t, &RECORD, res)
}

func TestDecodeRecordV2Encoding(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	id := make([]byte, 2)
	binary.BigEndian.PutUint16(id, record.ENCODING_RECORD_V2)
	buffer.Write(id)

	err := record.NewEncoder(buffer).EncodeRecordV2(RECORD, nil)
	require.NoError(t, err)

	//-- act
	res, err := record.NewDecoder(buffer).Decode(nil)

	//-- assert
	require.NoError(t, err)
	assert.Equal(t, &RECORD, res)
}

func TestDecodeWhereStreamTooShortReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	_, res := record.NewDecoder(buffer).DecodeRecordV2(nil)

	//-- assert
	assert.ErrorIs(t, res, io.EOF)
}

func TestDecodeWithUnknownEncodingIdReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	buffer.Write([]byte{0, 0})

	//-- act
	_, res := record.NewDecoder(buffer).Decode(nil)

	//-- assert
	assert.ErrorContains(t, res, "unknown encoding id")
}
