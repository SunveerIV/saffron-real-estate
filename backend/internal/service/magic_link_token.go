package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/token"
)

type MagicLinkTokenService struct {
	magicLinkTokens *repository.MagicLinkTokenRepository
	users           *UserService
	sessions        *SessionService
}

func NewMagicLinkTokenService(
	magicLinkTokens *repository.MagicLinkTokenRepository,
	users *UserService,
	sessions *SessionService,
) *MagicLinkTokenService {
	return &MagicLinkTokenService{
		magicLinkTokens: magicLinkTokens,
		users:           users,
		sessions:        sessions,
	}
}

func (s *MagicLinkTokenService) Generate(ctx context.Context, email string) (string, error) {
	user, err := s.users.Get(ctx, email)
	if err != nil {
		return "", err
	}

	newToken := token.Generate()
	tokenHash := sha256.Sum256(newToken)
	_, err = s.magicLinkTokens.New(ctx, user.Id, tokenHash)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(newToken), nil
}

type VerifyMagicLinkResult struct {
	Token     string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *MagicLinkTokenService) Verify(ctx context.Context, encoded string) (VerifyMagicLinkResult, error) {
	if len(encoded) != base64.RawURLEncoding.EncodedLen(token.Size) {
		return VerifyMagicLinkResult{}, repository.ErrInvalidMagicLink
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) != token.Size {
		return VerifyMagicLinkResult{}, repository.ErrInvalidMagicLink
	}

	sessionToken := token.Generate()
	session, err := s.sessions.CreateFromMagicLink(
		ctx, sha256.Sum256(raw), sha256.Sum256(sessionToken), SessionLifetime,
	)
	if err != nil {
		return VerifyMagicLinkResult{}, err
	}
	return VerifyMagicLinkResult{
		Token:     base64.RawURLEncoding.EncodeToString(sessionToken),
		ExpiresAt: session.ExpiresAt,
	}, nil
}
