package repository

import (
	"crypto/sha256"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/tests"
)

func TestNewMagicLinkToken(t *testing.T) {
	pool := tests.NewTestDB(t)
	user, err := NewUserRepository(pool).GetOrCreateUser(tests.Ctx, "user@example.com")
	require.NoError(t, err)

	repo := NewMagicLinkTokenRepository(pool)
	hash := sha256.Sum256([]byte("token"))
	token, err := repo.New(tests.Ctx, user.Id, hash)
	require.NoError(t, err)
	require.True(t, token.Id.Valid)
	require.Equal(t, user.Id, token.UserId)
	require.Equal(t, hash[:], token.TokenHash)
	require.Equal(t, 15*time.Minute, token.ExpiresAt.Sub(token.CreatedAt))

	_, err = repo.New(tests.Ctx, user.Id, hash)
	require.Error(t, err)
	for _, id := range []pgtype.UUID{{}, {Valid: true}} {
		_, err = repo.New(tests.Ctx, id, sha256.Sum256([]byte("other token")))
		require.ErrorIs(t, err, ErrInvalidUserId)
	}
}
