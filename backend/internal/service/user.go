package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"

	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/token"
	"saffronreal.estate/backend/internal/util"
)

var (
	ErrInvalidEmail = errors.New("invalid email")
)

type UserService struct {
	users           *repository.UserRepository
	magicLinkTokens *MagicLinkTokenService
}

func NewUserService(
	users *repository.UserRepository,
	magicLinkTokens *MagicLinkTokenService,
) *UserService {
	return &UserService{
		users:           users,
		magicLinkTokens: magicLinkTokens,
	}
}

func (s *UserService) Create(ctx context.Context, email string) (model.User, error) {
	if !util.ValidateEmail(email) {
		return model.User{}, ErrInvalidEmail
	}

	email = strings.ToLower(email)

	return s.users.GetOrCreateUser(ctx, email)
}

func (s *UserService) Get(ctx context.Context, email string) (model.User, error) {
	if !util.ValidateEmail(email) {
		return model.User{}, ErrInvalidEmail
	}

	email = strings.ToLower(email)

	return s.users.GetUser(ctx, email)
}

func (s *UserService) GetMagicLinkToken(ctx context.Context, email string) (string, error) {
	if !util.ValidateEmail(email) {
		return "", ErrInvalidEmail
	}

	email = strings.ToLower(email)

	user, err := s.users.GetUser(ctx, email)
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
