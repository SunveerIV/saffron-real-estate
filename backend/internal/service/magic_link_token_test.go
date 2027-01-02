package service

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/tests"
)

func newTestMagicLinkTokenService(pool *pgxpool.Pool, users *UserService) *MagicLinkTokenService {
	return NewMagicLinkTokenService(
		repository.NewMagicLinkTokenRepository(pool),
		users,
		NewSessionService(repository.NewSessionRepository(pool)),
	)
}

func TestGenerateMagicLinkToken(t *testing.T) {
	pool := tests.NewTestDB(t)
	users := newTestUserService(pool)
	tokens := newTestMagicLinkTokenService(pool, users)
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

func TestVerifyReturnsCookieDetails(t *testing.T) {
	pool := tests.NewTestDB(t)
	users := newTestUserService(pool)
	tokens := newTestMagicLinkTokenService(pool, users)
	user, err := users.Create(t.Context(), "buyer@example.com")
	require.NoError(t, err)
	link, err := tokens.Generate(t.Context(), user.Email)
	require.NoError(t, err)

	result, err := tokens.Verify(t.Context(), link)
	require.NoError(t, err)
	raw, err := base64.RawURLEncoding.DecodeString(result.Token)
	require.NoError(t, err)
	require.Len(t, raw, 32)
	hash := sha256.Sum256(raw)

	rows, err := pool.Query(t.Context(), "SELECT * FROM sessions WHERE token_hash = $1", hash[:])
	require.NoError(t, err)
	session, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.Session])
	require.NoError(t, err)
	require.True(t, session.Id.Valid)
	require.Equal(t, user.Id, session.UserId)
	require.False(t, session.CreatedAt.IsZero())
	require.Equal(t, 24*time.Hour, session.ExpiresAt.Sub(session.CreatedAt))
	require.True(t, session.ExpiresAt.Equal(result.ExpiresAt))
	require.Equal(t, hash[:], session.TokenHash)

	encoded, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), result.Token)

	data, err := json.Marshal(session)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	require.Len(t, fields, 4)
	for _, key := range []string{"id", "user_id", "created_at", "expires_at"} {
		require.Contains(t, fields, key)
	}
}
