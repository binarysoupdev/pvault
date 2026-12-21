package vault_test

import (
	"pvault/vault"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitializeVaultWherePathAlreadyExistsReturnsError(t *testing.T) {
	//-- act
	_, res := vault.InitializeNew(t.TempDir())

	//-- assert
	assert.ErrorContains(t, res, "vault path already exists")
}

func TestOpenVaultWherePathNotFoundReturnsError(t *testing.T) {
	//-- act
	_, res := vault.Open("invalid")

	//-- assert
	assert.ErrorContains(t, res, "vault not found")
}
