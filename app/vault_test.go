package app_test

import (
	"path/filepath"
	"pvault/app"
	"pvault/vault"
	"strings"
	"testing"

	"github.com/binarysoupdev/go-commando/test"
	"github.com/binarysoupdev/tinsel/pipe"
	"github.com/stretchr/testify/suite"
)

type VaultTestSuite struct {
	test.CommandSuite[*app.VaultCommand]
}

func TestVaultCommandSuite(t *testing.T) {
	suite.Run(t, &VaultTestSuite{
		CommandSuite: test.NewCommandSuite(app.NewVaultCommand()),
	})
}

//========================================================

func (s *VaultTestSuite) TestRunInitFailsWhenVaultPathAlreadyExists() {
	//-- act
	s.RunCommand("-vault", s.T().TempDir(), "-init")

	//-- assert
	s.RequireResultFail("vault path already exists")
}

func (s *VaultTestSuite) TestRunInitPassesAndInitializesVault() {
	//-- arrange
	PATH := filepath.Join(s.T().TempDir(), "vault")

	out := pipe.OpenStdout(1)
	defer out.Close()

	//-- act
	s.RunCommand("-vault", PATH, "-init")

	//-- assert
	s.RequireResultPass()
	s.Assert().DirExists(PATH)

	s.Assert().Contains(out.ReadLine(), "New Vault Initialized")
}

func (s *VaultTestSuite) TestRunBackupFailsWhereVaultNotFound() {
	//-- act
	s.RunCommand("-vault", "not/found", "-backup", "path")

	//-- assert
	s.RequireResultFail("vault not found")
}

func (s *VaultTestSuite) TestRunBackupFailsWhenBackupPathAlreadyExists() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	v.Close()

	//-- act
	s.RunCommand("-vault", v.Path, "-backup", "not/a/path")

	//-- assert
	s.RequireResultFail("error creating backup dir")
}

func (s *VaultTestSuite) TestRunBackupPassesAndBacksUpVault() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	v.Close()

	out := pipe.OpenStdout(2)
	defer out.Close()

	//-- act
	s.RunCommand("-vault", v.Path, "-backup", s.T().TempDir())

	//-- assert
	s.RequireResultPass()

	tokens := strings.Split(out.ReadLine(), ": ")
	s.Require().Len(tokens, 2)

	s.Assert().Contains(tokens[0], "Created Backup")
	s.Assert().DirExists(tokens[1])
}

func (s *VaultTestSuite) TestRunStatusFailsWhereVaultNoFound() {
	//-- act
	s.RunCommand("-vault", "invalid")

	//-- assert
	s.RequireResultFail("vault not found")
}

func (s *VaultTestSuite) TestRunStatusPasses() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	v.Close()

	out := pipe.OpenStdout(2)
	defer out.Close()

	//-- act
	s.RunCommand("-vault", v.Path)

	//-- assert
	s.RequireResultPass()
	s.Assert().Contains(out.ReadLine(), v.Path)
}
