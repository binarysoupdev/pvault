package app_test

import (
	"os"
	"path/filepath"
	"pvault/app"
	"pvault/app/util"
	"pvault/vault"
	"pvault/vault/record/types"
	"testing"

	"github.com/binarysoupdev/go-commando/test"
	"github.com/binarysoupdev/tinsel/pipe"
	"github.com/stretchr/testify/suite"
)

type UnlockTestSuite struct {
	test.CommandSuite[*app.UnlockCommand]
}

func TestUnlockCommandSuite(t *testing.T) {
	suite.Run(t, &UnlockTestSuite{
		CommandSuite: test.NewCommandSuite(app.NewUnlockCommand()),
	})
}

//========================================================

func (s *UnlockTestSuite) TestRunFailsWhenOutInvalidPath() {
	//-- act
	s.RunCommand("-out", "invalid")

	//-- assert
	s.RequireResultFail("out: invalid path")
}

func (s *UnlockTestSuite) TestRunFailsWhenOutNotDir() {
	//-- arrange
	PATH := filepath.Join(s.T().TempDir(), "file.txt")
	os.WriteFile(PATH, []byte{}, 0666)

	//-- act
	s.RunCommand("-out", PATH)

	//-- assert
	s.RequireResultFail("out: invalid path")
}

func (s *UnlockTestSuite) TestRunFailsWhereVaultNotFound() {
	//-- act
	s.RunCommand("-vault", "not/found", "-out", s.T().TempDir())

	//-- assert
	s.RequireResultFail("vault not found")
}

func (s *UnlockTestSuite) TestRunFailsWhenNoSearchResults() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	//-- act
	s.RunCommand("-vault", v.Path, "-out", s.T().TempDir(), "-s", "no match")

	//-- assert
	s.RequireResultFail("no matches found")
}

func (s *UnlockTestSuite) TestRunFailsWithIncorrectPassword() {
	//-- arrange
	const PASSWORD = "Password123!"
	const NAME = "name"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	v.SaveRecord(types.NewPasswordRecord(NAME), func() string { return PASSWORD })

	io := pipe.OpenStdio(1, 2, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD+"x")
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-out", s.T().TempDir(), "-s", NAME)

	//-- assert
	s.RequireResultFail("error decoding record")

	s.Assert().Contains(io.ReadLine(), NAME)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
}

func (s *UnlockTestSuite) TestRunPassesAndUnlocksRecord() {
	//-- arrange
	const PASSWORD = "Password123!"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	v.SaveRecord(RECORD, func() string { return PASSWORD })

	OUT := filepath.Join(s.T().TempDir(), RECORD.ID.String()+".json")

	io := pipe.OpenStdio(1, 4, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-out", filepath.Dir(OUT), "-s", RECORD.Name)

	//-- assert
	s.RequireResultPass()

	r, err := util.DecodeJSONFile[types.PasswordRecord](OUT)
	s.Require().NoError(err)
	s.Assert().Equal(RECORD, r)

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Loaded Record")
	s.Assert().Contains(io.ReadLine(), OUT)
}
