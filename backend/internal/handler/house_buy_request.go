package handler

import (
	"context"
	"errors"
	"net/http"

	"saffronreal.estate/backend/internal/model"
	"saffronreal.estate/backend/internal/response"
	"saffronreal.estate/backend/internal/service"
	"saffronreal.estate/backend/internal/util"
)

type HouseBuyRequestService interface {
	Create(context.Context, service.CreateHouseBuyRequestParams) (model.HouseBuyRequest, error)
	GetHouseBuyRequests(context.Context, string) ([]model.HouseBuyRequest, error)
}

type HouseBuyRequestHandler struct {
	service HouseBuyRequestService
}

func NewHouseBuyRequestHandler(
	service HouseBuyRequestService,
) *HouseBuyRequestHandler {
	return &HouseBuyRequestHandler{
		service: service,
	}
}

type createHouseBuyRequest struct {
	Email             string `json:"email"`
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	Address           string `json:"address"`
	PriceOfferedCents *int64 `json:"price_offered_cents"`
	Comments          string `json:"comments"`
}

func (h *HouseBuyRequestHandler) NewBuyRequest(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request createHouseBuyRequest

	err := util.DecodeJSON(w, r, &request)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	if request.PriceOfferedCents == nil {
		writeBuyRequestError(w, service.ErrInvalidPriceOfferedCents)
		return
	}

	created, err := h.service.Create(r.Context(), service.CreateHouseBuyRequestParams{
		Email:             request.Email,
		FirstName:         request.FirstName,
		LastName:          request.LastName,
		Address:           request.Address,
		PriceOfferedCents: *request.PriceOfferedCents,
		Comments:          request.Comments,
	})
	if err != nil {
		writeBuyRequestError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, created)
}

func (h *HouseBuyRequestHandler) GetHouseBuyRequests(w http.ResponseWriter, r *http.Request) {
	requests, err := h.service.GetHouseBuyRequests(r.Context(), r.URL.Query().Get("email"))
	if err != nil {
		writeBuyRequestError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, requests)
}

func writeBuyRequestError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidFirstName):
		response.Error(w, http.StatusBadRequest, "invalid_first_name", service.ErrInvalidFirstName.Error())
	case errors.Is(err, service.ErrInvalidLastName):
		response.Error(w, http.StatusBadRequest, "invalid_last_name", service.ErrInvalidLastName.Error())
	case errors.Is(err, service.ErrInvalidAddress):
		response.Error(w, http.StatusBadRequest, "invalid_address", service.ErrInvalidAddress.Error())
	case errors.Is(err, service.ErrInvalidPriceOfferedCents):
		response.Error(w, http.StatusBadRequest, "invalid_price_offered_cents", service.ErrInvalidPriceOfferedCents.Error())
	case errors.Is(err, service.ErrInvalidComments):
		response.Error(w, http.StatusBadRequest, "invalid_comments", service.ErrInvalidComments.Error())
	default:
		writeUserError(w, err)
	}
}
