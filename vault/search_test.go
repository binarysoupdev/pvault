package vault_test

import (
	vault "pvault/vault"
	"pvault/vault/index"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestSearchNamesReturnsAllNamesSortedWhenTermEmpty(t *testing.T) {
	//-- arrange
	NAMES := []string{"Foo2", "Bar1", "Foo1"}

	v := vault.Vault{
		Map: index.IndexMap{
			NAMES[0]: uuid.New(),
			NAMES[1]: uuid.New(),
			NAMES[2]: uuid.New(),
		},
	}

	//-- act
	res, _ := v.SearchNames("")

	//-- assert
	assert.Equal(t, []string{NAMES[1], NAMES[2], NAMES[0]}, res)
}

func TestSearchNamesReturnsOnlyMatchesSortedWhenTermNotEmpty(t *testing.T) {
	//-- arrange
	NAMES := []string{"Foo2", "Bar1", "Foo1"}

	v := vault.Vault{
		Map: index.IndexMap{
			NAMES[0]: uuid.New(),
			NAMES[1]: uuid.New(),
			NAMES[2]: uuid.New(),
		},
	}

	//-- act
	res, _ := v.SearchNames("foo")

	//-- assert
	assert.Equal(t, []string{NAMES[2], NAMES[0]}, res)
}
