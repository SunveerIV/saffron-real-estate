package service

import (
	"context"

	"github.com/resend/resend-go/v4"
	"saffronreal.estate/backend/internal/email"
	"saffronreal.estate/backend/internal/routes"
)

const (
	MagicLinkSubject = "View Your Property Requests"
)

type SendEmailService struct {
	client           *resend.Client
	sendEmailAddress string
	magicLinkTokens  *MagicLinkTokenService
	frontendUrl      string
}

func NewEmailService(
	client *resend.Client,
	sendEmailAddress string,
	magicLinkTokens *MagicLinkTokenService,
	frontendUrl string,
) *SendEmailService {
	return &SendEmailService{
		client:           client,
		sendEmailAddress: sendEmailAddress,
		magicLinkTokens:  magicLinkTokens,
		frontendUrl:      frontendUrl,
	}
}

func (s *SendEmailService) sendEmail(ctx context.Context, params *resend.SendEmailRequest) error {
	_, err := s.client.Emails.SendWithContext(ctx, params)
	return err
}

func (s *SendEmailService) SendMagicLinkEmail(ctx context.Context, recipientEmail string) error {
	token, err := s.magicLinkTokens.Generate(ctx, recipientEmail)
	if err != nil {
		return err
	}

	body, err := email.RenderMagicLink(email.MagicLinkData{
		URL:               s.frontendUrl + routes.AuthVerifyPath + "?token=" + token,
		ExpirationMinutes: 15,
	})
	if err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		From:    s.sendEmailAddress,
		To:      []string{recipientEmail},
		Subject: MagicLinkSubject,
		Html:    body,
	}
	return s.sendEmail(ctx, params)
}
