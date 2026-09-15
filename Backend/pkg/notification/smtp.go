package notification

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
)

// SMTPNotifier sends plain-text emails through any SMTP relay
// (Gmail app password, Mailtrap, Mailhog, etc.).
type SMTPNotifier struct {
	host, from string
	port       int
	auth       smtp.Auth
}

func NewSMTP(host string, port int, user, password, from string) *SMTPNotifier {
	var auth smtp.Auth
	if user != "" {
		auth = smtp.PlainAuth("", user, password, host)
	}
	return &SMTPNotifier{host: host, port: port, from: from, auth: auth}
}

func (s *SMTPNotifier) Send(_ context.Context, msg Message) error {
	if msg.ToEmail == "" {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", s.from)
	fmt.Fprintf(&b, "To: %s\r\n", msg.ToEmail)
	fmt.Fprintf(&b, "Subject: %s\r\n", msg.Subject)
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n")
	b.WriteString(msg.Body)

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	if err := smtp.SendMail(addr, s.auth, extractAddr(s.from), []string{msg.ToEmail}, []byte(b.String())); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return nil
}

// extractAddr turns "Name <addr@x>" into "addr@x".
func extractAddr(from string) string {
	if i := strings.Index(from, "<"); i >= 0 {
		if j := strings.Index(from[i:], ">"); j > 0 {
			return from[i+1 : i+j]
		}
	}
	return from
}
