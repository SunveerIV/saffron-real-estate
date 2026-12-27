package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNCharString(t *testing.T) {
	s := NCharString(0)
	assert.Equal(t, 0, len(s))

	s = NCharString(2)
	assert.Equal(t, 2, len(s))
}
