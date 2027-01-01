package service

import (
	"github.com/resend/resend-go/v4"
	"saffronreal.estate/backend/internal/email"
)

const (
	MagicLinkSubject = "View Your Property Requests"
)

type SendEmailService struct {
	client           *resend.Client
	sendEmailAddress string
}

func NewEmailService(client *resend.Client, sendEmailAddress string) *SendEmailService {
	return &SendEmailService{
		client:           client,
		sendEmailAddress: sendEmailAddress,
	}
}

func (s *SendEmailService) sendEmail(params *resend.SendEmailRequest) error {
	_, err := s.client.Emails.Send(params)
	return err
}

func (s *SendEmailService) SendMagicLinkEmail(recipientEmail string) error {
	body, err := email.RenderMagicLink(email.MagicLinkData{
		URL:               "https://saffronreal.estate",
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
	return s.sendEmail(params)
}
