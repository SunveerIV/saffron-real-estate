package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"

	"saffronreal.estate/backend/internal/response"
)

type testEmailSender struct {
	recipients chan string
	release    chan struct{}
	err        error
	ctxErr     error
}

func (s *testEmailSender) SendMagicLinkEmail(ctx context.Context, recipient string) error {
	s.recipients <- recipient
	<-s.release
	s.ctxErr = ctx.Err()
	return s.err
}

func TestGetMagicLink(t *testing.T) {
	const valid = `{"email":"user@example.com"}`
	for _, tc := range []struct {
		name, input        string
		deliveryErr        error
		status             int
		errorCode, message string
	}{
		{"malformed JSON", `{`, nil, http.StatusBadRequest, "invalid_json", "invalid request body"},
		{"invalid email", `{"email":"invalid"}`, nil, http.StatusBadRequest, "invalid_email", "invalid email"},
		{"delivery succeeds", valid, nil, http.StatusAccepted, "", ""},
		{"delivery fails", valid, errors.New("delivery failed"), http.StatusAccepted, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				sender := &testEmailSender{recipients: make(chan string, 2), release: make(chan struct{}), err: tc.deliveryErr}
				req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/magic-link", strings.NewReader(tc.input))
				ctx, cancel := context.WithCancel(req.Context())
				req = req.WithContext(ctx)
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				returned := false
				go func() {
					NewSendEmailHandler(sender).GetMagicLink(w, req)
					returned = true
				}()

				// Hold delivery open until the handler has returned.
				synctest.Wait()
				returnedBeforeDelivery := returned
				cancel() // Simulate net/http canceling the request after the handler returns.
				close(sender.release)
				synctest.Wait()
				if sender.ctxErr != nil {
					t.Errorf("request cancellation interrupted delivery: %v", sender.ctxErr)
				}
				if !returnedBeforeDelivery {
					t.Error("handler waited for email delivery")
				}
				if w.Code != tc.status {
					t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body)
				}

				if tc.status == http.StatusBadRequest {
					if len(sender.recipients) != 0 {
						t.Error("attempted delivery for invalid input")
					}
					var body response.ErrorBody
					if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
						t.Fatal(err)
					}
					if body.Error.Code != tc.errorCode || body.Error.Message != tc.message {
						t.Errorf("unexpected error: %+v", body.Error)
					}
					return
				}
				if len(sender.recipients) != 1 || <-sender.recipients != "user@example.com" {
					t.Error("expected exactly one delivery attempt to user@example.com")
				}
				var body sendEmailRequest
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if body.Email != "user@example.com" {
					t.Errorf("unexpected email: %q", body.Email)
				}
			})
		})
	}
}
