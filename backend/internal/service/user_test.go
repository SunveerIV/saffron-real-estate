package service

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/tests"
)

func newTestUserService(pool *pgxpool.Pool) *UserService {
	tokens := NewMagicLinkTokenService(repository.NewMagicLinkTokenRepository(pool))
	return NewUserService(repository.NewUserRepository(pool), tokens)
}

func TestGetMagicLinkToken(t *testing.T) {
	pool := tests.NewTestDB(t)
	s := newTestUserService(pool)
	const email = "buyer@example.com"

	_, err := s.GetMagicLinkToken(tests.Ctx, "invalid_email")
	require.ErrorIs(t, err, ErrInvalidEmail)
	_, err = s.GetMagicLinkToken(tests.Ctx, email)
	require.ErrorIs(t, err, repository.ErrUserNotFound)

	user, err := s.Create(tests.Ctx, email)
	require.NoError(t, err)
	encoded, err := s.GetMagicLinkToken(tests.Ctx, strings.ToUpper(email))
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

func TestCreateValidEmail(t *testing.T) {
	pool := tests.NewTestDB(t)
	s := newTestUserService(pool)
	email := "user@example.com"

	user, err := s.Create(tests.Ctx, email)
	assert.Equal(t, email, user.Email)
	assert.NoError(t, err)
}

func TestCreateInvalidEmail(t *testing.T) {
	pool := tests.NewTestDB(t)
	s := newTestUserService(pool)
	email := "invalid_email"

	_, err := s.Create(tests.Ctx, email)
	assert.ErrorIs(t, err, ErrInvalidEmail)

	_, err = s.Get(tests.Ctx, email)
	assert.ErrorIs(t, err, ErrInvalidEmail)
}

func TestToLowercase(t *testing.T) {
	pool := tests.NewTestDB(t)
	s := newTestUserService(pool)
	email := "ValidCapitalEmail@Example.com"

	_, err := s.Create(tests.Ctx, email)

	user, err := s.Get(tests.Ctx, email)
	assert.NoError(t, err)
	assert.Equal(t, "validcapitalemail@example.com", user.Email)

	user, err = s.Get(tests.Ctx, strings.ToLower(email))
	assert.NoError(t, err)
	assert.Equal(t, "validcapitalemail@example.com", user.Email)
}
