package channels

import (
	"context"
	"errors"
	"fmt"
	"net/smtp"
	"strings"
)

// SMTP sends notification emails. Emails always include an unsubscribe path
// in the body and the List-Unsubscribe header.
type SMTP struct {
	Addr     string
	From     string
	Username string
	Password string
	AppURL   string
}

// NewSMTP builds the email adapter.
func NewSMTP(addr, from, username, password, appURL string) *SMTP {
	if appURL == "" {
		appURL = "http://localhost:3000"
	}
	return &SMTP{Addr: addr, From: from, Username: username, Password: password, AppURL: appURL}
}

// SendNotification implements notifyapp.EmailSender.
func (s *SMTP) SendNotification(_ context.Context, to, subject, body string) error {
	if s == nil || s.Addr == "" || s.From == "" {
		return errors.New("smtp is not configured")
	}
	if !strings.Contains(strings.ToLower(body), "unsubscribe") {
		body += "\nUnsubscribe: " + s.AppURL + "/settings/notifications\n"
	}
	unsub := s.AppURL + "/settings/notifications"
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nList-Unsubscribe: <%s>\r\n\r\n%s",
		s.From, to, subject, unsub, body)
	host := s.Addr
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}
	var auth smtp.Auth
	if s.Username != "" {
		auth = smtp.PlainAuth("", s.Username, s.Password, host)
	}
	return smtp.SendMail(s.Addr, auth, s.From, []string{to}, []byte(msg))
}
