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

func TestEncodeDecodeLegacy(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD := func() string { return "Password123!" }
	RECORD := types.LegacyRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeLegacy(RECORD, PASSWORD)
	require.NoError(t, err)

	res, err := record.NewDecoder(buffer).DecodeLegacy(PASSWORD)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, RECORD, *res)
}

func TestEncodeDecodeLegacyWithIncorrectPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	PASSWORD1 := func() string { return "Password123!" }
	PASSWORD2 := func() string { return "Password123!x" }
	RECORD := types.LegacyRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).EncodeLegacy(RECORD, PASSWORD1)
	require.NoError(t, err)

	_, res := record.NewDecoder(buffer).DecodeLegacy(PASSWORD2)

	//-- assert
	assert.ErrorContains(t, res, "message authentication failed")
}

func TestEncodeLegacyWithNilPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	res := record.NewEncoder(buffer).EncodeLegacy(types.LegacyRecord{}, nil)

	//-- assert
	assert.ErrorContains(t, res, "password required but not provided")
}

func TestDecodeLegacyWithNilPasswordReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	_, res := record.NewDecoder(buffer).DecodeLegacy(nil)

	//-- assert
	assert.ErrorContains(t, res, "password required but not provided")
}

func TestDecodeLegacyWhereStreamTooShortReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	PASSWORD := func() string { return "Password123!" }

	//-- act
	_, res := record.NewDecoder(buffer).DecodeLegacy(PASSWORD)

	//-- assert
	assert.ErrorIs(t, res, io.EOF)
}
