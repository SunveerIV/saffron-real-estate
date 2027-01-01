package service

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/tests"
)

func TestGenerateMagicLinkToken(t *testing.T) {
	pool := tests.NewTestDB(t)
	users := newTestUserService(pool)
	tokens := NewMagicLinkTokenService(repository.NewMagicLinkTokenRepository(pool), users)
	const email = "buyer@example.com"

	_, err := tokens.Generate(tests.Ctx, "invalid_email")
	require.ErrorIs(t, err, ErrInvalidEmail)
	_, err = tokens.Generate(tests.Ctx, email)
	require.ErrorIs(t, err, repository.ErrUserNotFound)

	user, err := users.Create(tests.Ctx, email)
	require.NoError(t, err)
	encoded, err := tokens.Generate(tests.Ctx, strings.ToUpper(email))
	require.NoError(t, err)
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	require.NoError(t, err)
	require.Len(t, raw, 32)

	var storedHash []byte
	err = pool.QueryRow(tests.Ctx, "SELECT token_hash FROM magic_link_tokens WHERE user_id = $1", user.Id).Scan(&storedHash)
	require.NoError(t, err)
	hash := sha256.Sum256(raw)
	require.Equal(t, hash[:], storedHash)
}
