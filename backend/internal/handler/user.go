package handler

import (
	"errors"
	"net/http"

	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/response"
	"saffronreal.estate/backend/internal/service"
)

func writeUserError(
	w http.ResponseWriter,
	err error,
) {
	switch {
	case errors.Is(err, repository.ErrUserNotFound):
		response.Error(
			w,
			http.StatusNotFound,
			"user_not_found",
			"user not found",
		)

	case errors.Is(err, repository.ErrEmailConflict):
		response.Error(
			w,
			http.StatusConflict,
			"email_conflict",
			"email is already in use",
		)

	case errors.Is(err, service.ErrInvalidEmail):
		response.Error(
			w,
			http.StatusBadRequest,
			"invalid_email",
			"email address is invalid",
		)

	default:
		response.Error(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"an internal server error occurred)",
		)
	}
}
