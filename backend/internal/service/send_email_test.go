package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/resend/resend-go/v4"
	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/tests"
)

func TestSendMagicLinkEmail(t *testing.T) {
	const from = "login@example.org"
	const to = "buyer@example.com"

	pool := tests.NewTestDB(t)
	users := newTestUserService(pool)
	tokens := NewMagicLinkTokenService(repository.NewMagicLinkTokenRepository(pool), users)
	_, err := users.Create(tests.Ctx, to)
	require.NoError(t, err)

	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"accepted", http.StatusOK, `{"id":"email-id"}`, false},
		{"rejected", http.StatusForbidden, `{"message":"delivery rejected","statusCode":403,"name":"validation_error"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var msg resend.SendEmailRequest
				if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
					t.Error(err)
				} else if msg.From != from || len(msg.To) != 1 || msg.To[0] != to {
					t.Errorf("unexpected sender or recipients: %q -> %v", msg.From, msg.To)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}))
			defer server.Close()

			client := resend.NewClient("test-key")
			baseURL, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			client.BaseURL = baseURL
			err = NewEmailService(client, from, tokens, server.URL).SendMagicLinkEmail(tests.Ctx, to)
			if tc.wantErr {
				require.ErrorContains(t, err, "delivery rejected")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
