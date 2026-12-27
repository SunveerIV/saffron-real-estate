package tests

import "strings"

func NCharString(n int) string {
	var sb strings.Builder

	sb.Grow(n)
	for i := 0; i < n; i++ {
		sb.WriteByte('a')
	}

	return sb.String()
}
