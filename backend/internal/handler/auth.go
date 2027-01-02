package handler

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/response"
	"saffronreal.estate/backend/internal/service"
)

type magicLinkVerifier interface {
	Verify(context.Context, string) (service.VerifyMagicLinkResult, error)
}

type AuthHandler struct {
	verifier     magicLinkVerifier
	secureCookie bool
}

func NewAuthHandler(verifier magicLinkVerifier, secureCookie bool) *AuthHandler {
	return &AuthHandler{
		verifier:     verifier,
		secureCookie: secureCookie,
	}
}

func (h *AuthHandler) Verify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")

	// ServeMux also matches HEAD on GET routes. A probe must not consume a link.
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	query, err := url.ParseQuery(r.URL.RawQuery)
	tokens := query["token"]
	if err != nil || len(tokens) != 1 || tokens[0] == "" {
		response.Error(w, http.StatusBadRequest, "invalid_token", "expected one magic link token")
		return
	}

	result, err := h.verifier.Verify(r.Context(), tokens[0])
	if errors.Is(err, repository.ErrInvalidMagicLink) {
		response.Error(w, http.StatusUnauthorized, "invalid_token", "invalid or expired magic link")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", "could not create session")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    result.Token,
		Path:     "/",
		Expires:  result.ExpiresAt.UTC(),
		MaxAge:   int(service.SessionLifetime.Seconds()),
		HttpOnly: true,
		Secure:   h.secureCookie || r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}
