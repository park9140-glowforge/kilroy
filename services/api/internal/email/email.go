package email

import (
	"context"
	"fmt"
	"net/smtp"
	"time"
)

type Config struct {
	Host string
	Port int
}

type Sender struct {
	cfg Config
}

func NewSender(cfg Config) *Sender {
	return &Sender{cfg: cfg}
}

func (s *Sender) Send(ctx context.Context, from, to, subject, body string) error {
	if s.cfg.Host == "" || s.cfg.Port == 0 {
		return fmt.Errorf("email sender misconfigured")
	}

	address := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		fmt.Sprintf("Date: %s", time.Now().Format(time.RFC1123Z)),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
	}

	message := append(headers, "", body)
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return smtp.SendMail(address, nil, from, []string{to}, []byte(joinLines(message)))
	}
}

func joinLines(lines []string) string {
	out := ""
	for i, line := range lines {
		if i > 0 {
			out += "\r\n"
		}
		out += line
	}
	return out
}
