package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"pvault/app"
	"pvault/app/util"
	"pvault/vault"
	"pvault/vault/record"
	"pvault/vault/record/types"
	"strings"
	"testing"

	"github.com/binarysoupdev/go-commando/test"
	"github.com/binarysoupdev/tinsel/pipe"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
)

type CreateTestSuite struct {
	test.CommandSuite[*app.CreateCommand]
}

func TestCreateCommandSuite(t *testing.T) {
	suite.Run(t, &CreateTestSuite{
		CommandSuite: test.NewCommandSuite(app.NewCreateCommand()),
	})
}

func (*CreateTestSuite) decodeRecordFile(path string, password record.PasswordFunc) (record.Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return record.NewDecoder(file).Decode(password)
}

//========================================================

func (s *CreateTestSuite) TestRunFailsWhenNameIsEmpty() {
	//-- act
	s.RunCommand("-name", "")

	//-- assert
	s.RequireResultFail("name: cannot be empty")
}

func (s *CreateTestSuite) TestRunFailsWhenOutInvalidPath() {
	//-- act
	s.RunCommand("-name", "foo", "-out", "invalid")

	//-- assert
	s.RequireResultFail("out: invalid path")
}

func (s *CreateTestSuite) TestRunFailsWhenOutNotDir() {
	//-- arrange
	PATH := filepath.Join(s.T().TempDir(), "file.txt")
	os.WriteFile(PATH, []byte{}, 0666)

	//-- act
	s.RunCommand("-name", "foo", "-out", PATH)

	//-- assert
	s.RequireResultFail("out: invalid path")
}

func (s *CreateTestSuite) TestRunFailsWhenPasswordLengthTooLarge() {
	//-- act
	s.RunCommand("-name", "foo", "-password", fmt.Sprintf("%d", util.MAX_PASSWORD_LENGTH+1))

	//-- assert
	s.RequireResultFail("password: cannot be longer")
}

func (s *CreateTestSuite) TestRunBackupFailsWhereVaultNotFound() {
	//-- act
	s.RunCommand("-vault", "not/found", "-name", "foo")

	//-- assert
	s.RequireResultFail("vault not found")
}

func (s *CreateTestSuite) TestRunFailsWhenNameAlreadyExists() {
	//-- arrange
	const NAME = "name"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	s.Require().NoError(v.SaveRecord(types.NewPasswordRecord(NAME), nil))

	//-- act
	s.RunCommand("-vault", v.Path, "-name", NAME)

	//-- assert
	s.RequireResultFail("name already exists")
}

func (s *CreateTestSuite) TestRunPassesAndCreatesNewRecordWithNoPassword() {
	//-- arrange
	const NAME = "name"
	const LENGTH = 30

	OUT := s.T().TempDir()

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	out := pipe.OpenStdout(2)
	defer out.Close()

	//-- act
	s.RunCommand("-vault", v.Path, "-name", NAME, "-out", OUT, "-password", fmt.Sprintf("%d", LENGTH))

	//-- assert
	s.RequireResultPass()

	tokens := strings.Split(out.ReadLine(), ": ")
	s.Require().Len(tokens, 2)

	id, err := uuid.Parse(tokens[1])
	s.Require().NoError(err)

	_, err = s.decodeRecordFile(v.RecordPath(id), nil)
	s.Require().NoError(err)

	r, err := util.DecodeJSONFile[types.PasswordRecord](filepath.Join(OUT, id.String()+".json"))
	s.Require().NoError(err)
	s.Assert().Len(r.Password, LENGTH)

	s.Assert().Contains(tokens[0], "Created Record")
	s.Assert().Contains(out.ReadLine(), OUT)
}
