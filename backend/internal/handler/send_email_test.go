package handler

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

type testEmailSender struct{ calls int }

func (s *testEmailSender) SendMagicLinkEmail(string) error {
	s.calls++
	return errors.New("delivery failed")
}

func TestMagicLinkErrorResponse(t *testing.T) {
	for _, tc := range []struct {
		email         string
		status, calls int
		message       string
	}{
		{"invalid", 400, 0, "invalid email"},
		{"user@example.com", 500, 1, "error sending email"},
	} {
		t.Run(tc.email, func(t *testing.T) {
			sender := &testEmailSender{}
			req := httptest.NewRequest("POST", "/api/v1/auth/magic-link", strings.NewReader(`{"email":"`+tc.email+`"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			NewSendEmailHandler(sender).GetMagicLink(w, req)
			var body struct{ Error struct{ Message string } }
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || sender.calls != tc.calls || body.Error.Message != tc.message {
				t.Fatalf("status %d, calls %d, body %s", w.Code, sender.calls, w.Body)
			}
		})
	}
}
