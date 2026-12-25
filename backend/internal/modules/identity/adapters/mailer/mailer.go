// Package mailer sends identity verification and password reset emails over
// SMTP. The identity module owns this adapter so it does not import another
// module's adapter.
package mailer

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// defaultSMTPTimeout bounds one complete SMTP conversation when the caller's
// context has no shorter deadline.
const defaultSMTPTimeout = 10 * time.Second

// SMTP sends identity emails. An empty address disables sending.
type SMTP struct {
	Addr     string
	From     string
	Username string
	Password string
	// Timeout bounds one send. Zero uses defaultSMTPTimeout.
	Timeout time.Duration
}

// NewSMTP builds the SMTP mailer.
func NewSMTP(addr, from, username, password string) *SMTP {
	return &SMTP{
		Addr:     addr,
		From:     from,
		Username: username,
		Password: password,
		Timeout:  defaultSMTPTimeout,
	}
}

// SendVerification implements app.Mailer.
func (s *SMTP) SendVerification(ctx context.Context, to, locale, link string) error {
	subject, body := verificationContent(locale, link)
	return s.send(ctx, to, subject, body)
}

// SendPasswordReset implements app.Mailer.
func (s *SMTP) SendPasswordReset(ctx context.Context, to, locale, link string) error {
	subject, body := resetContent(locale, link)
	return s.send(ctx, to, subject, body)
}

// verificationContent returns the bilingual verification subject and body.
// Arabic is the default; English is used only for the en locale.
func verificationContent(locale, link string) (string, string) {
	if locale == "en" {
		return "Verify your NEX email",
			fmt.Sprintf("Confirm your email address to activate your NEX account:\n\n%s\n\nThis link expires in 24 hours. If you did not create an account, ignore this email.\n", link)
	}
	return "تحقق من بريدك الإلكتروني في NEX",
		fmt.Sprintf("أكد عنوان بريدك الإلكتروني لتفعيل حسابك في NEX:\n\n%s\n\nتنتهي صلاحية هذا الرابط خلال 24 ساعة. إذا لم تنشئ حساباً، تجاهل هذه الرسالة.\n", link)
}

// resetContent returns the bilingual password-reset subject and body.
func resetContent(locale, link string) (string, string) {
	if locale == "en" {
		return "Reset your NEX password",
			fmt.Sprintf("Use this link to set a new password:\n\n%s\n\nThis link expires in 1 hour. If you did not ask for a reset, ignore this email.\n", link)
	}
	return "إعادة تعيين كلمة المرور في NEX",
		fmt.Sprintf("استخدم هذا الرابط لتعيين كلمة مرور جديدة:\n\n%s\n\nتنتهي صلاحية هذا الرابط خلال ساعة واحدة. إذا لم تطلب إعادة التعيين، تجاهل هذه الرسالة.\n", link)
}

func (s *SMTP) send(ctx context.Context, to, subject, body string) error {
	if s == nil || s.Addr == "" || s.From == "" {
		return errors.New("smtp is not configured")
	}
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = defaultSMTPTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := ctx.Deadline()

	// RFC 2047 encodes Arabic subjects so mail clients render them correctly.
	encodedSubject := mime.QEncoding.Encode("UTF-8", subject)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s",
		s.From, to, encodedSubject, body)

	host := s.Addr
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}

	dialer := &net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", s.Addr)
	if err != nil {
		return smtpError(ctx, deadline, err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("smtp: set deadline: %w", err)
	}
	// Closing the connection on cancellation wakes a blocked SMTP read/write
	// before the deadline.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return smtpError(ctx, deadline, err)
	}
	defer func() { _ = c.Close() }()
	if err := c.Hello("localhost"); err != nil {
		return smtpError(ctx, deadline, err)
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return smtpError(ctx, deadline, err)
		}
	}
	if s.Username != "" {
		if ok, _ := c.Extension("AUTH"); !ok {
			return errors.New("smtp: server does not support AUTH")
		}
		if err := c.Auth(smtp.PlainAuth("", s.Username, s.Password, host)); err != nil {
			return smtpError(ctx, deadline, err)
		}
	}
	if err := c.Mail(s.From); err != nil {
		return smtpError(ctx, deadline, err)
	}
	if err := c.Rcpt(to); err != nil {
		return smtpError(ctx, deadline, err)
	}
	w, err := c.Data()
	if err != nil {
		return smtpError(ctx, deadline, err)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return smtpError(ctx, deadline, err)
	}
	if err := w.Close(); err != nil {
		return smtpError(ctx, deadline, err)
	}
	return smtpError(ctx, deadline, c.Quit())
}

// smtpError reports the context failure when cancellation or the deadline
// ended the conversation, so callers can tell it apart from a server error.
func smtpError(ctx context.Context, deadline time.Time, err error) error {
	if err == nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("smtp: %w", ctxErr)
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() && !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("smtp: %w", context.DeadlineExceeded)
	}
	return err
}
