package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/repository"
)

type HouseBuyRequestService struct {
	houseBuyRequests *repository.HouseBuyRequestRepository
	users            *UserService
}

var (
	ErrInvalidFirstName         = errors.New("first_name must contain 1 to 20 characters after trimming spaces")
	ErrInvalidLastName          = errors.New("last_name must contain 1 to 20 characters after trimming spaces")
	ErrInvalidAddress           = errors.New("address must contain 1 to 200 characters after trimming spaces")
	ErrInvalidPriceOfferedCents = errors.New("price_offered_cents is required and must be nonnegative")
	ErrInvalidComments          = errors.New("comments must not be more than 200 chars")
)

type CreateHouseBuyRequestParams struct {
	Email             string
	FirstName         string
	LastName          string
	Address           string
	PriceOfferedCents int64
	Comments          string
}

func NewHouseBuyRequestService(
	houseBuyRequests *repository.HouseBuyRequestRepository,
	users *UserService,
) *HouseBuyRequestService {
	return &HouseBuyRequestService{
		houseBuyRequests: houseBuyRequests,
		users:            users,
	}
}

func (s *HouseBuyRequestService) Create(
	ctx context.Context,
	params CreateHouseBuyRequestParams,
) (model.HouseBuyRequest, error) {
	err := validateHouseBuyRequest(params)
	if err != nil {
		return model.HouseBuyRequest{}, err
	}

	user, err := s.users.Create(ctx, params.Email)
	if err != nil {
		return model.HouseBuyRequest{}, err
	}

	return s.houseBuyRequests.NewHouseBuyRequest(
		ctx,
		repository.CreateHouseBuyRequestParams{
			UserId:            user.Id,
			FirstName:         params.FirstName,
			LastName:          params.LastName,
			Address:           params.Address,
			PriceOfferedCents: params.PriceOfferedCents,
			Comments:          params.Comments,
		},
	)
}

func (s *HouseBuyRequestService) GetHouseBuyRequests(
	ctx context.Context,
	email string,
) ([]model.HouseBuyRequest, error) {
	user, err := s.users.Get(ctx, email)
	if err != nil {
		return []model.HouseBuyRequest{}, err
	}

	return s.houseBuyRequests.GetHouseBuyRequests(ctx, user.Id)
}

func validateHouseBuyRequest(
	params CreateHouseBuyRequestParams,
) error {
	if n := utf8.RuneCountInString(strings.Trim(params.Address, " ")); n == 0 || n > 200 {
		return ErrInvalidAddress
	}

	if n := utf8.RuneCountInString(strings.Trim(params.FirstName, " ")); n == 0 || n > 20 {
		return ErrInvalidFirstName
	}

	if n := utf8.RuneCountInString(strings.Trim(params.LastName, " ")); n == 0 || n > 20 {
		return ErrInvalidLastName
	}

	if utf8.RuneCountInString(params.Comments) > 200 {
		return ErrInvalidComments
	}

	if params.PriceOfferedCents < 0 {
		return ErrInvalidPriceOfferedCents
	}

	return nil
}
