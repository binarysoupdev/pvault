package app_test

import (
	"os"
	"path/filepath"
	"pvault/app"
	"pvault/app/util"
	"pvault/vault"
	"pvault/vault/record"
	"pvault/vault/record/types"
	"testing"

	"github.com/binarysoupdev/go-commando/test"
	"github.com/binarysoupdev/tinsel/pipe"
	"github.com/stretchr/testify/suite"
)

type LockTestSuite struct {
	test.CommandSuite[*app.LockCommand]
}

func TestLockCommandSuite(t *testing.T) {
	suite.Run(t, &LockTestSuite{
		CommandSuite: test.NewCommandSuite(app.NewLockCommand()),
	})
}

func (*LockTestSuite) decodeRecordFile(path string, password record.PasswordFunc) (record.Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return record.NewDecoder(file).Decode(password)
}

//========================================================

func (s *LockTestSuite) TestRunFailsWithEmptyInputPath() {
	//-- act
	s.RunCommand("-in", "")

	//-- assert
	s.RequireResultFail("in: cannot be empty")
}

func (s *LockTestSuite) TestRunFailsWithInvalidInputRecord() {
	//-- act
	s.RunCommand("-in", "invalid")

	//-- assert
	s.RequireResultFail("invalid input record")
}

func (s *LockTestSuite) TestRunFailsWhereVaultNotFound() {
	//-- arrange
	PATH := filepath.Join(s.T().TempDir(), "input.json")
	s.Require().NoError(util.EncodeJSONFile(types.NewPasswordRecord(""), PATH, ""))

	//-- act
	s.RunCommand("-vault", "not/found", "-in", PATH)

	//-- assert
	s.RequireResultFail("vault not found")
}

func (s *LockTestSuite) TestRunFailsWithInvalidRecord() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	PATH := filepath.Join(s.T().TempDir(), "input.json")
	s.Require().NoError(util.EncodeJSONFile(types.NewPasswordRecord(""), PATH, ""))

	//-- act
	s.RunCommand("-vault", v.Path, "-in", PATH)

	//-- assert
	s.RequireResultFail("invalid record")
}

func (s *LockTestSuite) TestRunFailsWhenNameAlreadyExists() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	s.Require().NoError(v.SaveRecord(RECORD, nil))

	PATH := filepath.Join(s.T().TempDir(), "input.json")
	s.Require().NoError(util.EncodeJSONFile(types.NewPasswordRecord(RECORD.Name), PATH, ""))

	//-- act
	s.RunCommand("-vault", v.Path, "-in", PATH)

	//-- assert
	s.RequireResultFail("invalid record: name already exists")
}

func (s *LockTestSuite) TestRunFailsWithIncorrectVerifyPassword() {
	//-- arrange
	const PASSWORD = "Password123!"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	PATH := filepath.Join(s.T().TempDir(), "input.json")
	s.Require().NoError(util.EncodeJSONFile(types.NewPasswordRecord("name"), PATH, ""))

	io := pipe.OpenStdio(2, 3, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.Queue("PASSWORD: ", PASSWORD+"x")
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-in", PATH)

	//-- assert
	s.RequireResultFail("passwords do not match")

	s.Assert().Contains(io.ReadLine(), "Record Verified")
	s.Assert().Contains(io.ReadLine(), "New PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Verify PASSWORD")
}

func (s *LockTestSuite) TestRunPassesAndSavesRecord() {
	//-- arrange
	const PASSWORD = "Password123!"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	PATH := filepath.Join(s.T().TempDir(), "input.json")
	s.Require().NoError(util.EncodeJSONFile(RECORD, PATH, ""))

	io := pipe.OpenStdio(2, 5, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.Queue("PASSWORD: ", PASSWORD)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-in", PATH)

	//-- assert
	s.RequireResultPass()
	s.Assert().NoFileExists(PATH)

	_, err = s.decodeRecordFile(v.RecordPath(RECORD.ID), func() string { return PASSWORD })
	s.Require().NoError(err)

	s.Assert().Contains(io.ReadLine(), "Record Verified")
	s.Assert().Contains(io.ReadLine(), "New PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Verify PASSWORD")

	s.Require().Contains(io.ReadLine(), "Saved Record")
	s.Assert().Contains(io.ReadLine(), PATH)
}
