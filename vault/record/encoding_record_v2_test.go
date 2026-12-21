package record_test

import (
	"bytes"
	"io"
	"pvault/vault/record"
	"pvault/vault/record/types"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeDecodeRecordV2WithPasswordRecord(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD := func() string { return "Password123!" }
	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeRecordV2(RECORD, PASSWORD)
	require.NoError(t, err)

	res, err := record.NewDecoder(buffer).DecodeRecordV2(PASSWORD)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, &RECORD, res)
}

func TestEncodeDecodeRecordV2WithLegacyRecord(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD := func() string { return "Password123!" }
	RECORD := types.LegacyRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeRecordV2(RECORD, PASSWORD)
	require.NoError(t, err)

	res, err := record.NewDecoder(buffer).DecodeRecordV2(PASSWORD)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, &RECORD, res)
}

func TestEncodeDecodeRecordV2WithNoPassword(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeRecordV2(RECORD, nil)
	require.NoError(t, err)

	res, err := record.NewDecoder(buffer).DecodeRecordV2(nil)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, &RECORD, res)
}

func TestEncodeDecodeRecordV2WithIncorrectPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD1 := func() string { return "Password123!" }
	PASSWORD2 := func() string { return "Password123!x" }
	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeRecordV2(RECORD, PASSWORD1)
	require.NoError(t, err)

	_, res := record.NewDecoder(buffer).DecodeRecordV2(PASSWORD2)

	//-- assert
	assert.ErrorContains(t, res, "message authentication failed")
}

func TestEncodeDecodeRecordV2WithMissingPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD := func() string { return "Password123!" }
	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeRecordV2(RECORD, PASSWORD)
	require.NoError(t, err)

	_, res := record.NewDecoder(buffer).DecodeRecordV2(nil)

	//-- assert
	assert.ErrorContains(t, res, "password required but not provided")
}

func TestEncodeRecordV2WithNilRecordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	res := record.NewEncoder(buffer).EncodeRecordV2(nil, nil)

	//-- assert
	assert.ErrorContains(t, res, "unsupported record type")
}

func TestDecodeRecordV2WhereStreamTooShortReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	PASSWORD := func() string { return "Password123!" }

	//-- act
	_, res := record.NewDecoder(buffer).DecodeRecordV2(PASSWORD)

	//-- assert
	assert.ErrorIs(t, res, io.EOF)
}

func TestDecodeRecordV2WithUnknownRecordTypeReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	buffer.Write([]byte{0, 0})

	//-- act
	_, res := record.NewDecoder(buffer).DecodeRecordV2(nil)

	//-- assert
	assert.ErrorContains(t, res, "unknown record type")
}
