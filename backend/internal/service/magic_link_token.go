package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/repository"
)

type MagicLinkTokenService struct {
	magicLinkTokens *repository.MagicLinkTokenRepository
}

func NewMagicLinkTokenService(magicLinkTokens *repository.MagicLinkTokenRepository) *MagicLinkTokenService {
	return &MagicLinkTokenService{
		magicLinkTokens: magicLinkTokens,
	}
}

func (s *MagicLinkTokenService) New(ctx context.Context, userUuid pgtype.UUID, tokenHash [32]byte) (*model.MagicLinkToken, error) {
	return s.magicLinkTokens.New(ctx, userUuid, tokenHash)
}
