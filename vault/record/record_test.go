package record_test

import (
	"pvault/vault/record"
	"pvault/vault/record/types"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateRecordValid(t *testing.T) {
	//-- arrange
	r := types.NewPasswordRecord("name")

	//-- act
	res := record.Validate(r)

	//-- assert
	require.NoError(t, res)
}

func TestValidateRecordWithNilRecordReturnsError(t *testing.T) {
	//-- act
	res := record.Validate(nil)

	//-- assert
	assert.ErrorContains(t, res, "record is nil")
}

func TestValidateRecordWithNilIdReturnsError(t *testing.T) {
	//-- arrange
	r := types.PasswordRecord{
		ID:   uuid.Nil,
		Name: "name",
	}

	//-- act
	res := record.Validate(r)

	//-- assert
	assert.ErrorContains(t, res, "id cannot be nil (all zeroes)")
}

func TestValidateRecordWithEmptyNameReturnsError(t *testing.T) {
	//-- arrange
	r := types.PasswordRecord{
		ID:   uuid.New(),
		Name: "",
	}

	//-- act
	res := record.Validate(r)

	//-- assert
	assert.ErrorContains(t, res, "name cannot be empty")
}
