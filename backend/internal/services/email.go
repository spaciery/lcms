package services

import (
	"fmt"
	"net/smtp"

	"github.com/spaciery/lcms/internal/config"
)

type EmailService struct {
	config *config.Config
}

func NewEmailService(config *config.Config) *EmailService {
	return &EmailService{config: config}
}

func (s *EmailService) SendEmail(to, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		s.config.SMTP.From, to, subject, body)

	var auth smtp.Auth
	if s.config.SMTP.User != "" && s.config.SMTP.Password != "" {
		auth = smtp.PlainAuth("", s.config.SMTP.User, s.config.SMTP.Password, s.config.SMTP.Host)
	}

	addr := s.config.SMTP.Host + ":" + s.config.SMTP.Port
	return smtp.SendMail(addr, auth, s.config.SMTP.From, []string{to}, []byte(msg))
}

func (s *EmailService) SendMultipleEmails(recipients []string, subject, body string) error {
	for _, recipient := range recipients {
		if err := s.SendEmail(recipient, subject, body); err != nil {
			return fmt.Errorf("failed to send email to %s: %v", recipient, err)
		}
	}
	return nil
}
