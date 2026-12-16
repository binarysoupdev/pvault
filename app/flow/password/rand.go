package password_flow

import (
	"crypto/rand"
	"math/big"
)

func NewRandom(len int) string {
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

	return string(password)
}
