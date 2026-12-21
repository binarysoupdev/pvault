package index_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"pvault/vault/index"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeIndexMap(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	INDEX := index.IndexMap{
		"name1": uuid.New(),
		"name2": uuid.New(),
	}

	id := make([]byte, 2)
	binary.BigEndian.PutUint16(id, index.ENCODING_INDEX_MAP)
	buffer.Write(id)

	err := index.NewEncoder(buffer).EncodeIndexMap(INDEX)
	require.NoError(t, err)

	//-- act
	res, err := index.NewDecoder(buffer).Decode()

	//-- assert
	require.NoError(t, err)
	assert.Equal(t, INDEX, res)
}

func TestDecodeWhereStreamTooShortReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}

	//-- act
	_, res := index.NewDecoder(buffer).Decode()

	//-- assert
	assert.ErrorIs(t, res, io.EOF)
}

func TestDecodeWithUnknownEncodingIdReturnsError(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	buffer.Write([]byte{0, 0})

	//-- act
	_, res := index.NewDecoder(buffer).Decode()

	//-- assert
	assert.ErrorContains(t, res, "unknown encoding id")
}
