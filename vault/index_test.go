package vault_test

import (
	"os"
	"pvault/vault"
	"pvault/vault/index"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVaultSaveLoadIndex(t *testing.T) {
	//-- arrange
	v := vault.New(t.TempDir())
	MAP := index.IndexMap{
		"name": uuid.New(),
	}

	//-- act
	v.Map = MAP
	err := v.SaveIndex()
	require.NoError(t, err)

	v.Map = nil
	err = v.LoadIndex()
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, MAP, v.Map)
}

func TestVaultSaveIndexWithInvalidPathReturnsError(t *testing.T) {
	//-- arrange
	v := vault.New("invalid")
	v.Map = index.IndexMap{
		"name": uuid.New(),
	}

	//-- act
	res := v.SaveIndex()

	//-- assert
	assert.ErrorContains(t, res, "no such file")
}

//TODO: TestVaultSaveIndexWithNilIndexReturnsError

func TestVaultLoadIndexWithInvalidPathReturnsError(t *testing.T) {
	//-- arrange
	v := vault.New("invalid")

	//-- act
	res := v.LoadIndex()

	//-- assert
	assert.ErrorContains(t, res, "no such file")
}

func TestVaultLoadIndexWithInvalidIndexFileReturnsError(t *testing.T) {
	//-- arrange
	v := vault.New(t.TempDir())
	os.WriteFile(v.IndexPath(), []byte{}, 0666)

	//-- act
	res := v.LoadIndex()

	//-- assert
	assert.ErrorContains(t, res, "error decoding index")
}
