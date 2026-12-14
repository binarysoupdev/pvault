package vault_flow_test

import (
	"path/filepath"
	"pvault/app/config"
	vault_flow "pvault/app/flow/vault"
	"pvault/vault"
	"regexp"
	"testing"

	"github.com/binarysoupdev/go-extensions/file"
	"github.com/binarysoupdev/tinsel/pipe"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackupVaultReturnsErrorWhenBackupPathInvalid(t *testing.T) {
	//-- arrange
	CONFIG := config.Config{
		BackupPath: filepath.Join(t.TempDir(), "invalid.txt"),
	}
	require.NoError(t, file.CreateEmpty(CONFIG.BackupPath))

	//-- act
	res := vault_flow.BackupVault(vault.Vault{}, CONFIG)

	//-- assert
	require.ErrorContains(t, res, "error validating \"config.backup_path\"")
}

func TestBackupVaultReturnsNoErrorAndBacksUpVault(t *testing.T) {
	//-- arrange
	DIR_REGEX := regexp.MustCompile(`"([^"]*)"`)

	CONFIG := config.Config{
		VaultPath:  filepath.Join(t.TempDir(), "vault"),
		BackupPath: t.TempDir(),
	}

	v, err := vault.InitializeNew(CONFIG.VaultPath, "")
	require.NoError(t, err)

	out := pipe.OpenStdout(1)
	defer out.Close()

	//-- act
	res := vault_flow.BackupVault(v, CONFIG)

	//-- assert
	require.NoError(t, res)

	line := out.ReadLine()
	require.Contains(t, line, "[+] Created Backup")

	match := DIR_REGEX.FindStringSubmatch(line)
	require.Len(t, match, 2)
	assert.DirExists(t, match[1])
}
