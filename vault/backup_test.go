package vault_test

import (
	"path/filepath"

	"pvault/vault"
	"pvault/vault/index"
	"pvault/vault/record/types"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackupWherePathNotFoundReturnsError(t *testing.T) {
	//-- act
	_, _, res := vault.Vault{}.Backup("invalid")

	//-- assert
	assert.ErrorContains(t, res, "error creating backup dir")
}

func TestBackupBacksUpFilesAndIgnoreMissingFiles(t *testing.T) {
	//-- arrange
	v, _ := vault.InitializeNew(filepath.Join(t.TempDir(), "vault"))
	defer v.Close()

	v.Map = index.IndexMap{
		"name0": uuid.New(),
	}

	RECORD1 := types.NewPasswordRecord("name1")
	RECORD2 := types.NewPasswordRecord("name2")

	v.SaveRecord(RECORD1, nil)
	v.SaveRecord(RECORD2, nil)

	//-- act
	path, n, err := v.Backup(t.TempDir())

	//-- assert
	require.NoError(t, err)
	assert.Equal(t, 4, n)

	res, err := vault.Open(path)
	require.NoError(t, err)

	assert.Equal(t, v.Map, res.Map)
	assert.FileExists(t, res.LogPath())

	r1, err := res.LoadRecord(RECORD1.Name, nil)
	assert.Equal(t, &RECORD1, r1)

	r2, err := res.LoadRecord(RECORD2.Name, nil)
	assert.Equal(t, &RECORD2, r2)
}
