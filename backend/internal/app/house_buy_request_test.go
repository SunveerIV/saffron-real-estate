package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"saffronreal.estate/backend/internal/app"
	"saffronreal.estate/backend/internal/config"
	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/response"
	"saffronreal.estate/backend/tests"
)

const buyRequestPath = "/api/v1/house-buy-requests"

func TestPostHouseBuyRequest(t *testing.T) {
	pool := tests.NewTestDB(t)
	router, err := app.New(pool, config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	body := `{"email":"buyer@example.com","first_name":"Sam","last_name":"Lee","address":"123 Main St","price_offered_cents":12345678,"comments":"Hello"}`
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, buyRequestPath, strings.NewReader(body)))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var created model.HouseBuyRequest
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	require.True(t, created.Id.Valid)
	require.Equal(t, int64(12345678), created.PriceOfferedCents)
	require.Equal(t, "Hello", created.Comments)

	user, err := repository.NewUserRepository(pool).GetUser(t.Context(), "buyer@example.com")
	require.NoError(t, err)
	requests, err := repository.NewHouseBuyRequestRepository(pool).GetHouseBuyRequests(t.Context(), user.Id)
	require.NoError(t, err)
	require.Len(t, requests, 1)
	stored, err := json.Marshal(requests[0])
	require.NoError(t, err)
	require.JSONEq(t, string(stored), w.Body.String())

	list := httptest.NewRecorder()
	router.ServeHTTP(list, httptest.NewRequest(http.MethodGet, buyRequestPath+"?email=buyer@example.com", nil))
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	require.JSONEq(t, "["+string(stored)+"]", list.Body.String())
}

func TestBuyRequestBadInput(t *testing.T) {
	router, err := app.New(tests.NewTestDB(t), config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ body, code string }{
		{`{"unknown":1}`, "invalid_json"},
		{`{"price_offered_cents":0}`, "invalid_address"},
		{`{"address":"A","first_name":"Sam","last_name":"Lee","price_offered_cents":-1}`, "invalid_price_offered_cents"},
		{`{"address":"A","first_name":"Sam","last_name":"Lee","price_offered_cents":0}`, "invalid_email"},
		{`{"email":"buyer@example.com","first_name":"Sam","last_name":"Lee","address":"123 Main St","price_offered_cents":12345678,"comments":"` + tests.NCharString(201) + `"}`, "invalid_comments"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, buyRequestPath, strings.NewReader(tc.body)))
			require.Equal(t, http.StatusBadRequest, w.Code)
			var result response.ErrorBody
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
			require.Equal(t, tc.code, result.Error.Code)
		})
	}
}
