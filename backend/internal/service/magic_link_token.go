package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"

	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/token"
)

type MagicLinkTokenService struct {
	magicLinkTokens *repository.MagicLinkTokenRepository
	users           *UserService
}

func NewMagicLinkTokenService(
	magicLinkTokens *repository.MagicLinkTokenRepository,
	users *UserService,
) *MagicLinkTokenService {
	return &MagicLinkTokenService{
		magicLinkTokens: magicLinkTokens,
		users:           users,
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
