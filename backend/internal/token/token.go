package token

import "crypto/rand"

const Size = 32

func Generate() []byte {
	b := make([]byte, Size)
	rand.Read(b)
	return b
}
