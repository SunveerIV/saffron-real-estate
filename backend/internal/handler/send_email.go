package handler

import (
	"context"
	"log"
	"net/http"
	"time"

	"saffronreal.estate/backend/internal/response"
	"saffronreal.estate/backend/internal/util"
)

type emailSender interface {
	SendMagicLinkEmail(context.Context, string) error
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

	deliveryCtx := context.WithoutCancel(r.Context())
	go func(recipient string) {
		ctx, cancel := context.WithTimeout(deliveryCtx, 30*time.Second)
		defer cancel()

		if err := h.service.SendMagicLinkEmail(ctx, recipient); err != nil {
			log.Printf("failed to send magic link: %v", err)
		}
	}(req.Email)

	response.JSON(w, http.StatusAccepted, req)
}
