package handler

import (
	"log"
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

	go func(recipient string) {
		if err := h.service.SendMagicLinkEmail(recipient); err != nil {
			log.Printf("failed to send magic link: %v", err)
		}
	}(req.Email)

	response.JSON(w, http.StatusAccepted, req)
}
