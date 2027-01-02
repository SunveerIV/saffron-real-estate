package service

import (
	"context"
	"time"

	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/repository"
)

const SessionLifetime = 24 * time.Hour

type SessionService struct {
	sessions *repository.SessionRepository
}

func NewSessionService(sessions *repository.SessionRepository) *SessionService {
	return &SessionService{sessions: sessions}
}

func (s *SessionService) CreateFromMagicLink(
	ctx context.Context,
	linkHash, sessionHash [32]byte,
	lifetime time.Duration,
) (model.Session, error) {
	return s.sessions.CreateFromMagicLink(ctx, linkHash, sessionHash, lifetime)
}
