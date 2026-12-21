package index_test

import (
	"bytes"
	"encoding/binary"
	"pvault/vault/index"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeWithIndexMap(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	id := make([]byte, 2)

	INDEX := index.IndexMap{
		"name1": uuid.New(),
		"name2": uuid.New(),
	}

	//-- act
	err := index.NewEncoder(buffer).Encode(INDEX)
	require.NoError(t, err)

	buffer.Read(id)

	res, err := index.NewDecoder(buffer).DecodeIndexMap()
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, uint16(index.ENCODING_INDEX_MAP), binary.BigEndian.Uint16(id))
	assert.Equal(t, INDEX, res)
}
