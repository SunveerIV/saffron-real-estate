package handler

import (
	"fmt"
	"net/http"

	"saffronreal.estate/backend/internal/response"
	"saffronreal.estate/backend/internal/util"
)

type emailSender interface {
	SendMagicLinkEmail(string) error
}

type SendEmailHandler struct {
	service emailSender
}

func NewSendEmailHandler(service emailSender) *SendEmailHandler {
	return &SendEmailHandler{
		service: service,
	}
}

type sendEmailRequest struct {
	Email string `json:"email"`
}

func (h *SendEmailHandler) GetMagicLink(w http.ResponseWriter, r *http.Request) {
	var req sendEmailRequest

	err := util.DecodeJSON(w, r, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	if !util.ValidateEmail(req.Email) {
		response.Error(w, http.StatusBadRequest, "invalid_email", "invalid email")
		return
	}

	err = h.service.SendMagicLinkEmail(req.Email)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", "error sending email")
		fmt.Println(err)
		return
	}

	response.JSON(w, http.StatusCreated, req)
}
