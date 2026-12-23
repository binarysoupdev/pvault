package app_test

import (
	"fmt"
	"path/filepath"
	"pvault/app"
	"pvault/tools/clipboard"
	"pvault/tools/qrcode"
	"pvault/vault"
	"pvault/vault/record/types"
	"testing"

	"github.com/binarysoupdev/go-commando/test"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/tinsel/pipe"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
)

type CopyTestSuite struct {
	test.CommandSuite[*app.CopyCommand]
	Clipboard *clipboard.MockClipboard
	QRCode    *qrcode.MockRenderer
}

func TestCopyCommandSuite(t *testing.T) {
	s := CopyTestSuite{
		Clipboard: clipboard.Mock(),
		QRCode:    qrcode.Mock(),
	}

	s.CommandSuite = test.NewCommandSuite(app.NewCopyCommand(s.Clipboard, s.QRCode))
	suite.Run(t, &s)
}

func (s *CopyTestSuite) SetupTest() {
	*s.Clipboard = clipboard.MockClipboard{}
	*s.QRCode = qrcode.MockRenderer{}
}

//========================================================

func (s *CopyTestSuite) TestRunFailsWhereVaultNotFound() {
	//-- act
	s.RunCommand("-vault", "not/found")

	//-- assert
	s.RequireResultFail("vault not found")
}

func (s *CopyTestSuite) TestRunFailsWhenNoSearchResults() {
	//-- arrange
	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	//-- act
	s.RunCommand("-vault", v.Path, "-s", "no match")

	//-- assert
	s.RequireResultFail("no matches found")
}

func (s *CopyTestSuite) TestRunFailsWithIncorrectPassword() {
	//-- arrange
	const PASSWORD = "Password123!"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	v.SaveRecord(types.NewPasswordRecord(RECORD.Name), func() string { return PASSWORD })

	io := pipe.OpenStdio(1, 2, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD+"x")
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name)

	//-- assert
	s.RequireResultFail("error decoding record")

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
}

func (s *CopyTestSuite) TestRunShowPassesAndCopiesToTerminal() {
	//-- arrange
	const PASSWORD = "Password123!"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.PasswordRecord{
		ID:       uuid.New(),
		Name:     "name",
		Password: "password",
	}
	v.SaveRecord(RECORD, func() string { return PASSWORD })

	io := pipe.OpenStdio(1, 4, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name, "-show")

	//-- assert
	s.RequireResultPass()

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Loaded Record")

	s.Assert().Contains(io.ReadLine(), RECORD.Password)
}

func (s *CopyTestSuite) TestRunFailsWhenErrorCopyingToClipboard() {
	//-- arrange
	const CLIPBOARD_ERROR = "clipboard error"
	const PASSWORD = "Password123!"

	s.Clipboard.UnsupportedError = errors.New(CLIPBOARD_ERROR)
	s.Clipboard.WriteError = errors.New("")

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	v.SaveRecord(RECORD, func() string { return PASSWORD })

	io := pipe.OpenStdio(1, 4, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name)

	//-- assert
	s.RequireResultFail("error copying to clipboard")
	s.Assert().Contains(io.ReadLine(), fmt.Sprintf("WARNING: %s", CLIPBOARD_ERROR))

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Loaded Record")
}

func (s *CopyTestSuite) TestRunPassesAndCopiesPassword() {
	//-- arrange
	const PASSWORD = "Password123!"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	v.SaveRecord(RECORD, func() string { return PASSWORD })

	io := pipe.OpenStdio(1, 4, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name)

	//-- assert
	s.RequireResultPass()
	s.Assert().Equal(RECORD.Password, s.Clipboard.Data)

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Loaded Record")
	s.Assert().Contains(io.ReadLine(), "copied to clipboard")
}

func (s *CopyTestSuite) TestRunQRFailsWithErrorRenderingToQRCode() {
	//-- arrange
	const PASSWORD = "Password123!"
	s.QRCode.RenderError = errors.New("")

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	v.SaveRecord(RECORD, func() string { return PASSWORD })

	io := pipe.OpenStdio(1, 3, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name, "-qr")

	//-- assert
	s.RequireResultFail("error rendering qr-code")

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Loaded Record")
}

func (s *CopyTestSuite) TestRunQRPassesAndRendersPasswordAsQRCode() {
	//-- arrange
	const PASSWORD = "Password123!"

	v, err := vault.InitializeNew(filepath.Join(s.T().TempDir(), "vault"))
	s.Require().NoError(err)
	defer v.Close()

	RECORD := types.NewPasswordRecord("name")
	v.SaveRecord(RECORD, func() string { return PASSWORD })

	io := pipe.OpenStdio(1, 3, false)
	defer io.Close()

	//-- act
	io.Queue("PASSWORD: ", PASSWORD)
	io.EndQueue()

	s.RunCommand("-vault", v.Path, "-s", RECORD.Name, "-qr")

	//-- assert
	s.RequireResultPass()
	s.Assert().Equal(RECORD.Password, s.QRCode.Text)

	s.Assert().Contains(io.ReadLine(), RECORD.Name)
	s.Assert().Contains(io.ReadLine(), "Enter PASSWORD")
	s.Assert().Contains(io.ReadLine(), "Loaded Record")
}
