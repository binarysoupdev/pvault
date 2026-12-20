package util

import (
	"crypto/rand"
	"math/big"

	"github.com/binarysoupdev/go-extensions/errors"
)

const MAX_PASSWORD_LENGTH = 256

func NewRandomPassword(len uint) (string, error) {
	if len > MAX_PASSWORD_LENGTH {
		return "", errors.Format("password cannot be greater than %d", MAX_PASSWORD_LENGTH)
	}

	password := make([]byte, len)

	const START = 32 // SPACE
	const END = 126  // ~
	max := big.NewInt(END - START)

	for i := range password {
		num, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err) // rand.Reader should never fail
		}

		password[i] = byte(num.Int64() + START)
	}

	return string(password), nil
}
