package service

import (
	"github.com/resend/resend-go/v4"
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

func (s *SendEmailService) SendMagicLinkEmail(email string) error {
	params := &resend.SendEmailRequest{
		From:    s.sendEmailAddress,
		To:      []string{email},
		Subject: "Subject",
		Html:    "<p>Body</p>",
	}
	return s.sendEmail(params)
}
