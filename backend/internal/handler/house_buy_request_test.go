package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/internal/handler"
	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/response"
	"saffronreal.estate/backend/internal/service"
)

type fakeBuyRequests struct {
	params   *service.CreateHouseBuyRequestParams
	email    string
	created  model.HouseBuyRequest
	requests []model.HouseBuyRequest
	err      error
}

func (f *fakeBuyRequests) Create(_ context.Context, params service.CreateHouseBuyRequestParams) (model.HouseBuyRequest, error) {
	f.params = &params
	return f.created, f.err
}

func (f *fakeBuyRequests) GetHouseBuyRequests(_ context.Context, email string) ([]model.HouseBuyRequest, error) {
	f.email = email
	return f.requests, f.err
}

func TestNewBuyRequest(t *testing.T) {
	fake := &fakeBuyRequests{created: model.HouseBuyRequest{Address: "123 Main St", PriceOfferedCents: 12345678}}
	h := handler.NewHouseBuyRequestHandler(fake)
	body := `{"email":"buyer@example.com","first_name":"Sam","last_name":"Lee","address":"123 Main St","price_offered_cents":12345678,"comments":"Hello"}`
	w := httptest.NewRecorder()
	h.NewBuyRequest(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	require.Equal(t, &service.CreateHouseBuyRequestParams{
		Email: "buyer@example.com", FirstName: "Sam", LastName: "Lee", Address: "123 Main St", PriceOfferedCents: 12345678, Comments: "Hello",
	}, fake.params)
	require.Equal(t, http.StatusCreated, w.Code)
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))
	var result model.HouseBuyRequest
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	require.Equal(t, fake.created, result)
}

func TestNewBuyRequestInvalidJSON(t *testing.T) {
	for _, body := range []string{`{`, `{"unknown":1}`, `{} {}`} {
		t.Run(body, func(t *testing.T) {
			fake := &fakeBuyRequests{}
			h := handler.NewHouseBuyRequestHandler(fake)
			w := httptest.NewRecorder()
			h.NewBuyRequest(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
			require.Nil(t, fake.params)
			require.Equal(t, http.StatusBadRequest, w.Code)
			var result response.ErrorBody
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
			require.Equal(t, "invalid_json", result.Error.Code)
		})
	}
}

func TestNewBuyRequestRequiresPrice(t *testing.T) {
	for _, body := range []string{`{}`, `{"price_offered_cents":null}`} {
		t.Run(body, func(t *testing.T) {
			fake := &fakeBuyRequests{}
			h := handler.NewHouseBuyRequestHandler(fake)
			w := httptest.NewRecorder()
			h.NewBuyRequest(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
			require.Nil(t, fake.params)
			require.Equal(t, http.StatusBadRequest, w.Code)
			var result response.ErrorBody
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
			require.Equal(t, "invalid_price_offered_cents", result.Error.Code)
		})
	}
}

func TestNewBuyRequestServiceErrors(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{service.ErrInvalidAddress, http.StatusBadRequest, "invalid_address"},
		{service.ErrInvalidFirstName, http.StatusBadRequest, "invalid_first_name"},
		{service.ErrInvalidLastName, http.StatusBadRequest, "invalid_last_name"},
		{service.ErrInvalidPriceOfferedCents, http.StatusBadRequest, "invalid_price_offered_cents"},
		{service.ErrInvalidComments, http.StatusBadRequest, "invalid_comments"},
		{service.ErrInvalidEmail, http.StatusBadRequest, "invalid_email"},
		{errors.New("private database details"), http.StatusInternalServerError, "internal_error"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			h := handler.NewHouseBuyRequestHandler(&fakeBuyRequests{err: tc.err})
			w := httptest.NewRecorder()
			h.NewBuyRequest(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"price_offered_cents":0}`)))
			require.Equal(t, tc.status, w.Code)
			var result response.ErrorBody
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
			require.Equal(t, tc.code, result.Error.Code)
			require.NotContains(t, w.Body.String(), "private database details")
		})
	}
}

func TestGetHouseBuyRequests(t *testing.T) {
	fake := &fakeBuyRequests{requests: []model.HouseBuyRequest{{Address: "123 Main St"}, {Address: "456 Main St"}}}
	h := handler.NewHouseBuyRequestHandler(fake)
	w := httptest.NewRecorder()
	h.GetHouseBuyRequests(w, httptest.NewRequest(http.MethodGet, "/?email=buyer%2Btest@example.com", nil))
	require.Equal(t, "buyer+test@example.com", fake.email)
	require.Equal(t, http.StatusOK, w.Code)
	var result []model.HouseBuyRequest
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	require.Equal(t, fake.requests, result)
}
