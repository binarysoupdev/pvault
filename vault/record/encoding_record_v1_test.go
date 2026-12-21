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

func TestEncodeDecodeRecordV1(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD := func() string { return "Password123!" }
	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeRecordV1(RECORD, PASSWORD)
	require.NoError(t, err)

	res, err := record.NewDecoder(buffer).DecodeRecordV1(PASSWORD)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, RECORD, *res)
}

func TestEncodeDecodeRecordV1WithIncorrectPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD1 := func() string { return "Password123!" }
	PASSWORD2 := func() string { return "Password123!x" }
	RECORD := types.PasswordRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeRecordV1(RECORD, PASSWORD1)
	require.NoError(t, err)

	_, res := record.NewDecoder(buffer).DecodeRecordV1(PASSWORD2)

	//-- assert
	assert.ErrorContains(t, res, "message authentication failed")
}

func TestEncodeRecordV1WithNilPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	res := record.NewEncoder(buffer).EncodeRecordV1(types.PasswordRecord{}, nil)

	//-- assert
	assert.ErrorContains(t, res, "password required but not provided")
}

func TestDecodeRecordV1WithNilPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	_, res := record.NewDecoder(buffer).DecodeRecordV1(nil)

	//-- assert
	assert.ErrorContains(t, res, "password required but not provided")
}

func TestDecodeRecordV1WhereStreamTooShortReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	PASSWORD := func() string { return "Password123!" }

	//-- act
	_, res := record.NewDecoder(buffer).DecodeRecordV1(PASSWORD)

	//-- assert
	assert.ErrorIs(t, res, io.EOF)
}
