package mailer

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestVerificationContentIsBilingual(t *testing.T) {
	link := "https://app.nex.test/verify-email?token=secret"
	arSubject, arBody := verificationContent("ar", link)
	if !strings.Contains(arSubject, "NEX") || !strings.Contains(arBody, link) || !strings.Contains(arBody, "24") {
		t.Fatalf("arabic verification content = %q / %q", arSubject, arBody)
	}
	if strings.Contains(arBody, "Confirm your email") {
		t.Fatalf("arabic body contains english text: %q", arBody)
	}
	enSubject, enBody := verificationContent("en", link)
	if !strings.Contains(enSubject, "Verify") || !strings.Contains(enBody, link) || !strings.Contains(enBody, "24 hours") {
		t.Fatalf("english verification content = %q / %q", enSubject, enBody)
	}
}

func TestResetContentIsBilingual(t *testing.T) {
	link := "https://app.nex.test/reset-password?token=secret"
	arSubject, arBody := resetContent("ar", link)
	if !strings.Contains(arSubject, "NEX") || !strings.Contains(arBody, link) {
		t.Fatalf("arabic reset content = %q / %q", arSubject, arBody)
	}
	if strings.Contains(arBody, "set a new password") {
		t.Fatalf("arabic body contains english text: %q", arBody)
	}
	enSubject, enBody := resetContent("en", link)
	if !strings.Contains(enSubject, "Reset") || !strings.Contains(enBody, link) || !strings.Contains(enBody, "1 hour") {
		t.Fatalf("english reset content = %q / %q", enSubject, enBody)
	}
}

func TestUnconfiguredSMTPFails(t *testing.T) {
	var s SMTP
	if err := s.SendVerification(context.Background(), "a@example.com", "en", "https://x"); err == nil {
		t.Fatal("expected an error when smtp is not configured")
	}
	if err := s.SendPasswordReset(context.Background(), "a@example.com", "en", "https://x"); err == nil {
		t.Fatal("expected an error when smtp is not configured")
	}
}

func TestSMTPRespectsContextCancellation(t *testing.T) {
	lc := net.ListenConfig{}
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()
	// Accept and stay silent, like a stalled SMTP server.
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		time.Sleep(time.Second)
	}()

	m := NewSMTP(ln.Addr().String(), "no-reply@example.com", "", "")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = m.SendVerification(ctx, "a@example.com", "en", "https://x")
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("send did not stop on context deadline: %v", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("send error = %v, want context deadline exceeded", err)
	}
}

func TestSMTPSendsVerificationMessage(t *testing.T) {
	lc := net.ListenConfig{}
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()
	data := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		r := bufio.NewReader(conn)
		write := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }
		write("220 fake ESMTP")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			switch {
			case strings.HasPrefix(line, "EHLO"), strings.HasPrefix(line, "HELO"):
				write("250 fake")
			case strings.HasPrefix(line, "MAIL FROM"), strings.HasPrefix(line, "RCPT TO"):
				write("250 OK")
			case line == "DATA":
				write("354 End data with <CR><LF>.<CR><LF>")
				var b strings.Builder
				for {
					dl, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if dl == ".\r\n" || dl == ".\n" {
						break
					}
					b.WriteString(dl)
				}
				data <- b.String()
				write("250 OK")
			case line == "QUIT":
				write("221 Bye")
				return
			default:
				write("250 OK")
			}
		}
	}()

	m := NewSMTP(ln.Addr().String(), "no-reply@example.com", "", "")
	link := "https://app.nex.test/verify-email?token=secret"
	if err := m.SendVerification(context.Background(), "student@example.com", "en", link); err != nil {
		t.Fatalf("send verification: %v", err)
	}
	select {
	case msg := <-data:
		if !strings.Contains(msg, "To: student@example.com") || !strings.Contains(msg, link) {
			t.Fatalf("unexpected message: %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("smtp server did not receive the message")
	}
}
