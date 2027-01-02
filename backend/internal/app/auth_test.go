package app_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/internal/app"
	"saffronreal.estate/backend/internal/config"
	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/service"
	"saffronreal.estate/backend/tests"
)

const verifyPath = "/api/v1/auth/verify"

func issueMagicLink(t *testing.T, pool *pgxpool.Pool) (model.User, string) {
	t.Helper()
	users := service.NewUserService(repository.NewUserRepository(pool))
	user, err := users.Create(t.Context(), "buyer@example.com")
	require.NoError(t, err)
	links := service.NewMagicLinkTokenService(
		repository.NewMagicLinkTokenRepository(pool),
		users,
		service.NewSessionService(repository.NewSessionRepository(pool)),
	)
	encoded, err := links.Generate(t.Context(), user.Email)
	require.NoError(t, err)
	return user, encoded
}

func verifyRequest(router http.Handler, method, query string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, verifyPath+query, nil))
	return w
}

func TestVerifyMagicLink(t *testing.T) {
	pool := tests.NewTestDB(t)
	router, err := app.New(pool, config.Config{FrontendUrl: "https://example.com"})
	require.NoError(t, err)
	user, link := issueMagicLink(t, pool)
	query := "?token=" + link

	// A HEAD request must leave the link usable.
	head := verifyRequest(router, http.MethodHead, query)
	require.Equal(t, http.StatusMethodNotAllowed, head.Code)
	require.Empty(t, head.Result().Cookies())

	w := verifyRequest(router, http.MethodGet, query)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	require.Empty(t, w.Body.String())
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	cookies := w.Result().Cookies()
	require.Len(t, cookies, 1)
	cookie := cookies[0]
	require.Equal(t, "session", cookie.Name)
	require.Equal(t, "/", cookie.Path)
	require.True(t, cookie.HttpOnly)
	require.True(t, cookie.Secure)
	require.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	require.Equal(t, 86400, cookie.MaxAge)
	require.NotEqual(t, link, cookie.Value)
	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	require.NoError(t, err)
	require.Len(t, raw, 32)
	hash := sha256.Sum256(raw)

	var storedHash []byte
	var created, expires time.Time
	err = pool.QueryRow(t.Context(), `
		SELECT token_hash, created_at, expires_at FROM sessions WHERE user_id = $1
	`, user.Id).Scan(&storedHash, &created, &expires)
	require.NoError(t, err)
	require.Equal(t, hash[:], storedHash)
	require.Equal(t, 24*time.Hour, expires.Sub(created))
	require.Equal(t, expires.UTC().Truncate(time.Second), cookie.Expires)

	var remaining int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM magic_link_tokens").Scan(&remaining))
	require.Zero(t, remaining)
	replay := verifyRequest(router, http.MethodGet, query)
	require.Equal(t, http.StatusUnauthorized, replay.Code)
	require.Empty(t, replay.Result().Cookies())
}

func TestVerifyRejectsInvalidMagicLinks(t *testing.T) {
	pool := tests.NewTestDB(t)
	router, err := app.New(pool, config.Config{})
	require.NoError(t, err)
	_, link := issueMagicLink(t, pool)
	_, err = pool.Exec(t.Context(), "UPDATE magic_link_tokens SET expires_at = NOW() - INTERVAL '1 second'")
	require.NoError(t, err)

	for _, tc := range []struct {
		name, query string
		status      int
	}{
		{"missing", "", http.StatusBadRequest},
		{"empty", "?token=", http.StatusBadRequest},
		{"duplicate", "?token=a&token=b", http.StatusBadRequest},
		{"bad escape", "?token=a&token=%zz", http.StatusBadRequest},
		{"malformed", "?token=" + strings.Repeat("!", 43), http.StatusUnauthorized},
		{"short", "?token=YQ", http.StatusUnauthorized},
		{"unknown", "?token=" + strings.Repeat("A", 43), http.StatusUnauthorized},
		{"expired", "?token=" + link, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := verifyRequest(router, http.MethodGet, tc.query)
			require.Equal(t, tc.status, w.Code)
			require.Empty(t, w.Result().Cookies())
		})
	}
	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM sessions").Scan(&count))
	require.Zero(t, count)
}

func TestVerifyPreservesLinkOnSessionFailure(t *testing.T) {
	pool := tests.NewTestDB(t)
	router, err := app.New(pool, config.Config{})
	require.NoError(t, err)
	_, link := issueMagicLink(t, pool)
	query := "?token=" + link

	// Force the session insert to fail after the DELETE in the same statement.
	_, err = pool.Exec(t.Context(), "ALTER TABLE sessions ADD CONSTRAINT reject_insert CHECK (false)")
	require.NoError(t, err)
	failed := verifyRequest(router, http.MethodGet, query)
	require.Equal(t, http.StatusInternalServerError, failed.Code)
	require.Empty(t, failed.Result().Cookies())

	_, err = pool.Exec(t.Context(), "ALTER TABLE sessions DROP CONSTRAINT reject_insert")
	require.NoError(t, err)
	retry := verifyRequest(router, http.MethodGet, query)
	require.Equal(t, http.StatusNoContent, retry.Code)
	require.Len(t, retry.Result().Cookies(), 1)
}

func TestVerifyConcurrentRequests(t *testing.T) {
	pool := tests.NewTestDB(t)
	router, err := app.New(pool, config.Config{FrontendUrl: "http://localhost:6767"})
	require.NoError(t, err)
	_, link := issueMagicLink(t, pool)

	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			results <- verifyRequest(router, http.MethodGet, "?token="+link)
		}()
	}
	first, second := <-results, <-results
	if first.Code != http.StatusNoContent {
		first, second = second, first
	}
	require.Equal(t, http.StatusNoContent, first.Code)
	require.Len(t, first.Result().Cookies(), 1)
	require.False(t, first.Result().Cookies()[0].Secure)
	require.Equal(t, http.StatusUnauthorized, second.Code)
	require.Empty(t, second.Result().Cookies())
	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM sessions").Scan(&count))
	require.Equal(t, 1, count)
}
