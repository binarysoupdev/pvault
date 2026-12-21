package record_test

import (
	"bytes"
	"encoding/binary"
	"pvault/vault/record"
	"pvault/vault/record/types"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeEncodesUsingRecordV2Encoding(t *testing.T) {
	//-- arrange
	buffer := &bytes.Buffer{}
	id := make([]byte, 2)

	RECORD := &types.PasswordRecord{
		ID: uuid.New(),
	}

	//-- act
	err := record.NewEncoder(buffer).Encode(RECORD, nil)
	require.NoError(t, err)

	buffer.Read(id)

	res, err := record.NewDecoder(buffer).DecodeRecordV2(nil)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, uint16(record.ENCODING_RECORD_V2), binary.BigEndian.Uint16(id))
	assert.Equal(t, RECORD, res)
}
