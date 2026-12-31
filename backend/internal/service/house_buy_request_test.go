package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/tests"
)

func TestParams(t *testing.T) {
	pool := tests.NewTestDB(t)
	us := NewUserService(repository.NewUserRepository(pool))
	hbrs := NewHouseBuyRequestService(repository.NewHouseBuyRequestRepository(pool), us)

	const email = "user@example.com"

	_, err := us.Create(tests.Ctx, email)
	assert.NoError(t, err)

	params := CreateHouseBuyRequestParams{
		Email:             email,
		FirstName:         "A",
		LastName:          "B",
		Address:           "123 way",
		PriceOfferedCents: int64(10000000),
		Comments:          "comment",
	}

	params.Email = ""
	_, err = hbrs.Create(tests.Ctx, params)
	assert.ErrorIs(t, err, ErrInvalidEmail)
	params.Email = email
	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)

	params.FirstName = ""
	_, err = hbrs.Create(tests.Ctx, params)
	assert.ErrorIs(t, err, ErrInvalidFirstName)
	params.FirstName = "A"
	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)

	params.LastName = ""
	_, err = hbrs.Create(tests.Ctx, params)
	assert.ErrorIs(t, err, ErrInvalidLastName)
	params.LastName = "B"
	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)

	params.Address = ""
	_, err = hbrs.Create(tests.Ctx, params)
	assert.ErrorIs(t, err, ErrInvalidAddress)
	params.Address = "123 way"
	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)

	params.Comments = tests.NCharString(201)
	_, err = hbrs.Create(tests.Ctx, params)
	assert.ErrorIs(t, err, ErrInvalidComments)
	params.Comments = tests.NCharString(200)
	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)
	params.Comments = tests.NCharString(0)
	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)

	params.PriceOfferedCents = int64(-1)
	_, err = hbrs.Create(tests.Ctx, params)
	assert.ErrorIs(t, err, ErrInvalidPriceOfferedCents)
	params.PriceOfferedCents = int64(1000)
	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)
}

func TestNewUserCreation(t *testing.T) {
	pool := tests.NewTestDB(t)
	us := NewUserService(repository.NewUserRepository(pool))
	hbrs := NewHouseBuyRequestService(repository.NewHouseBuyRequestRepository(pool), us)

	const email = "user@example.com"

	params := CreateHouseBuyRequestParams{
		Email:             email,
		FirstName:         "A",
		LastName:          "B",
		Address:           "123 way",
		PriceOfferedCents: int64(10000000),
		Comments:          "comment",
	}

	_, err := hbrs.GetHouseBuyRequests(tests.Ctx, email)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)

	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)

	user, err := us.Get(tests.Ctx, email)
	assert.NoError(t, err)
	assert.True(t, user.Id.Valid)
	assert.Equal(t, email, user.Email)

	requests, err := hbrs.GetHouseBuyRequests(tests.Ctx, email)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(requests))
}

func TestMultipleBuyRequestsOnSameUser(t *testing.T) {
	pool := tests.NewTestDB(t)
	us := NewUserService(repository.NewUserRepository(pool))
	hbrs := NewHouseBuyRequestService(repository.NewHouseBuyRequestRepository(pool), us)

	const email = "user@example.com"

	user, err := us.Create(tests.Ctx, email)
	assert.NoError(t, err)

	requests, err := hbrs.GetHouseBuyRequests(tests.Ctx, email)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(requests))

	params := CreateHouseBuyRequestParams{
		Email:             user.Email,
		FirstName:         "A",
		LastName:          "B",
		Address:           "123 way",
		PriceOfferedCents: int64(10000000),
		Comments:          "comment",
	}

	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)
	requests, err = hbrs.GetHouseBuyRequests(tests.Ctx, email)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(requests))

	_, err = hbrs.Create(tests.Ctx, params)
	assert.NoError(t, err)
	requests, err = hbrs.GetHouseBuyRequests(tests.Ctx, email)
	assert.NoError(t, err)
	assert.Equal(t, 2, len(requests))
}

func TestHouseBuyRequestLengthLimits(t *testing.T) {
	valid := CreateHouseBuyRequestParams{
		FirstName:         " " + strings.Repeat("É", 20) + " ",
		LastName:          " " + strings.Repeat("李", 20) + " ",
		Address:           " " + strings.Repeat("街", 200) + " ",
		Comments:          strings.Repeat("é", 200),
		PriceOfferedCents: 0,
	}
	assert.NoError(t, validateHouseBuyRequest(valid))

	for _, tc := range []struct {
		name   string
		change func(*CreateHouseBuyRequestParams)
		want   error
	}{
		{"blank first name", func(p *CreateHouseBuyRequestParams) { p.FirstName = "   " }, ErrInvalidFirstName},
		{"blank last name", func(p *CreateHouseBuyRequestParams) { p.LastName = "   " }, ErrInvalidLastName},
		{"blank address", func(p *CreateHouseBuyRequestParams) { p.Address = "   " }, ErrInvalidAddress},
		{"20 character first name", func(p *CreateHouseBuyRequestParams) { p.FirstName = strings.Repeat("a", 21) }, ErrInvalidFirstName},
		{"20 character last name", func(p *CreateHouseBuyRequestParams) { p.LastName = strings.Repeat("b", 21) }, ErrInvalidLastName},
		{"200 character address", func(p *CreateHouseBuyRequestParams) { p.Address = strings.Repeat("c", 201) }, ErrInvalidAddress},
		{"comments count trailing spaces", func(p *CreateHouseBuyRequestParams) { p.Comments += " " }, ErrInvalidComments},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := valid
			tc.change(&params)
			assert.ErrorIs(t, validateHouseBuyRequest(params), tc.want)
		})
	}
}
