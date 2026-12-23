package app_test

import (
	"path/filepath"
	"pvault/app"
	"pvault/vault"
	"pvault/vault/record/types"
	"testing"

	"github.com/binarysoupdev/go-commando/test"
	"github.com/binarysoupdev/tinsel/pipe"
	"github.com/stretchr/testify/suite"
)

type DeleteTestSuite struct {
	test.CommandSuite[*app.DeleteCommand]
}

func TestDeleteCommandSuite(t *testing.T) {
	suite.Run(t, &DeleteTestSuite{
		CommandSuite: test.NewCommandSuite(app.NewDeleteCommand()),
	})
}

//========================================================

func (s *DeleteTestSuite) TestRunBackupFailsWhereVaultNotFound() {
	//-- act
	s.RunCommand("-vault", "not/found")

	//-- assert
	s.RequireResultFail("vault not found")
}

func (s *DeleteTestSuite) TestRunFailsWhenNoSearchResults() {
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	//-- act
	s.RunCommand("-vault", v.Path, "-s", "no match")

	//-- assert
	s.RequireResultFail("no matches found")
}

func (s *DeleteTestSuite) TestRunFailsWithIncorrectConfirmName() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	s.Require().NoError(v.SaveRecord(RECORD, nil))

	io := pipe.OpenStdio(1, 2, false)
	defer io.Close()

	//-- act
	io.Queue("NAME: ", RECORD.Name+"x")
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name)

	//-- assert
	s.RequireResultFail("names do not match")

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Confirm NAME")
}

func (s *DeleteTestSuite) TestRunPassesAndDeletesRecord() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	s.Require().NoError(v.SaveRecord(RECORD, nil))

	io := pipe.OpenStdio(1, 3, true)
	defer io.Close()

	//-- act
	io.Queue("NAME: ", RECORD.Name)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name)

	//-- assert
	s.RequireResultPass()
	s.Assert().NoFileExists(v.RecordPath(RECORD.ID))

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Confirm NAME")
	s.Assert().Contains(io.ReadLine(), "Deleted Record")
}
