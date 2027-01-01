package token

import (
	"crypto/rand"
)

func Generate() []byte {
	b := make([]byte, 32)
	rand.Read(b)
	return b
}
