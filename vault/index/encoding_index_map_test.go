package index_test

import (
	"bytes"
	"io"
	"pvault/vault/index"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeDecodeIndexMap(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	INDEX := index.IndexMap{
		"name1": uuid.New(),
		"name2": uuid.New(),
	}

	//-- act
	err := index.NewEncoder(buffer).EncodeIndexMap(INDEX)
	require.NoError(t, err)

	res, err := index.NewDecoder(buffer).DecodeIndexMap()
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, INDEX, res)
}

func TestDecodeIndexMapWhereStreamTooShortReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	_, res := index.NewDecoder(buffer).DecodeIndexMap()

	//-- assert
	assert.ErrorIs(t, res, io.EOF)
}

func TestDecodeIndexMapWhereEntryTooShortReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	buffer.Write([]byte{0, 1, 0, 0})

	//-- act
	_, res := index.NewDecoder(buffer).DecodeIndexMap()

	//-- assert
	assert.ErrorContains(t, res, "entry 0 too short")
}
