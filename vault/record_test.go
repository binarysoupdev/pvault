package vault_test

import (
	"os"
	"pvault/vault"
	"pvault/vault/index"
	"pvault/vault/record"
	"pvault/vault/record/types"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateRecordWhereRecordInvalidReturnsError(t *testing.T) {
	//-- act
	res := vault.Vault{}.ValidateRecord(nil)

	//-- assert
	assert.ErrorContains(t, res, "invalid record")
}

func TestValidateRecordWhereNameAlreadyExistsForAnotherRecordReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.Vault{
		Map: index.IndexMap{
			RECORD.Name: uuid.Nil,
		},
	}

	//-- act
	res := v.ValidateRecord(RECORD)

	//-- assert
	assert.ErrorContains(t, res, "name already exists")
}

func TestValidateRecordWhereNameExistsForSameRecordIsValid(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.Vault{
		Map: index.IndexMap{
			RECORD.Name: RECORD.ID,
		},
	}

	//-- act
	res := v.ValidateRecord(RECORD)

	//-- assert
	require.NoError(t, res)
}

func TestSaveRecordWhereRecordInvalidReturnsError(t *testing.T) {
	//-- act
	res := vault.Vault{}.SaveRecord(nil, nil)

	//-- assert
	assert.ErrorContains(t, res, "invalid record")
}

func TestSaveRecordWithInvalidVaultPathReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")
	v := vault.New("invalid")

	//-- act
	res := v.SaveRecord(RECORD, nil)

	//-- assert
	assert.ErrorIs(t, res, os.ErrNotExist)
}

func TestSaveRecordWithUnsupportedRecordTypeReturnsError(t *testing.T) {
	//-- arrange
	v := vault.New(t.TempDir())

	//-- act
	res := v.SaveRecord(types.Mock{}, nil)

	//-- assert
	assert.ErrorContains(t, res, "error encoding record")
}

func TestSaveRecordWithNewIdAndNewName(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")
	v := vault.New(t.TempDir())

	//-- act
	res := v.SaveRecord(RECORD, nil)

	//-- assert
	require.NoError(t, res)
	assert.Contains(t, v.Map, RECORD.Name)

	assert.FileExists(t, v.RecordPath(RECORD.ID))
	assert.FileExists(t, v.IndexPath())
}

func TestSaveRecordWithExistingIDAndNewName(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name + "x": RECORD.ID,
	}

	//-- act
	res := v.SaveRecord(RECORD, nil)

	//-- assert
	require.NoError(t, res)
	assert.Contains(t, v.Map, RECORD.Name)
	assert.Len(t, v.Map, 1)

	assert.FileExists(t, v.RecordPath(RECORD.ID))
	assert.FileExists(t, v.IndexPath())
}

func TestSaveRecordWithNewIDAndExistingNameReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name: uuid.Nil,
	}

	//-- act
	res := v.SaveRecord(RECORD, nil)

	//-- assert
	assert.ErrorContains(t, res, "invalid record")
}

func TestSaveRecordReturnsWithExistingIDAndExistingName(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name: RECORD.ID,
	}

	//-- act
	res := v.SaveRecord(RECORD, nil)

	//-- assert
	require.NoError(t, res)
	assert.Contains(t, v.Map, RECORD.Name)
	assert.Len(t, v.Map, 1)

	assert.FileExists(t, v.RecordPath(RECORD.ID))
	assert.FileExists(t, v.IndexPath())
}

func TestLoadRecordWhereNameNotFoundReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	//-- act
	_, res := vault.Vault{}.LoadRecord(RECORD.Name, nil)

	//-- assert
	assert.ErrorContains(t, res, "name not found")
}

func TestLoadRecordWhereRecordFileNotFoundReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name: RECORD.ID,
	}

	//-- act
	_, res := v.LoadRecord(RECORD.Name, nil)

	//-- assert
	assert.ErrorIs(t, res, os.ErrNotExist)
}

func TestLoadRecordWithInvalidRecordFileReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name: RECORD.ID,
	}

	os.WriteFile(v.RecordPath(RECORD.ID), []byte{}, 0666)

	//-- act
	_, res := v.LoadRecord(RECORD.Name, nil)

	//-- assert
	assert.ErrorContains(t, res, "error decoding record")
}

func TestLoadRecordReturnsRecord(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name: RECORD.ID,
	}

	file, _ := os.Create(v.RecordPath(RECORD.ID))
	record.NewEncoder(file).Encode(RECORD, nil)
	file.Close()

	//-- act
	res, err := v.LoadRecord(RECORD.Name, nil)

	//-- assert
	require.NoError(t, err)
	assert.Equal(t, &RECORD, res)
}

func TestLoadRecordWithLegacyRecordReturnsUpgradedRecord(t *testing.T) {
	//-- arrange
	RECORD := types.NewLegacyRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name: RECORD.ID,
	}

	file, _ := os.Create(v.RecordPath(RECORD.ID))
	record.NewEncoder(file).Encode(RECORD, nil)
	file.Close()

	//-- act
	res, err := v.LoadRecord(RECORD.Name, nil)

	//-- assert
	require.NoError(t, err)
	assert.IsType(t, &types.PasswordRecord{}, res)
	assert.Equal(t, RECORD.ID, res.GetID())
}

func TestDeleteRecordWhereNameNotFoundReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	//-- act
	_, res := vault.Vault{}.DeleteRecord(RECORD.Name)

	//-- assert
	assert.ErrorContains(t, res, "name not found")
}

func TestDeleteRecordWhereRecordFileNotFoundReturnsError(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New("invalid")
	v.Map = index.IndexMap{
		RECORD.Name: RECORD.ID,
	}

	//-- act
	_, res := v.DeleteRecord(RECORD.Name)

	//-- assert
	assert.ErrorContains(t, res, "error deleting record")
}

func TestDeleteRecordDeletesRecordAndReturnsID(t *testing.T) {
	//-- arrange
	RECORD := types.NewPasswordRecord("name")

	v := vault.New(t.TempDir())
	v.Map = index.IndexMap{
		RECORD.Name: RECORD.ID,
	}

	os.WriteFile(v.RecordPath(RECORD.ID), []byte{}, 0666)

	//-- act
	id, err := v.DeleteRecord(RECORD.Name)

	//-- assert
	require.NoError(t, err)
	assert.Equal(t, RECORD.ID, id)

	assert.Empty(t, v.Map)
	assert.NoFileExists(t, v.RecordPath(RECORD.ID))
}
