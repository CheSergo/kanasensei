// Package mailer sends transactional email (activation links). SMTP is optional:
// leave smtp_host empty to log emails only (typical development).
package mailer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/smtp"
	"net/url"
	"strings"
)

// Sender delivers mail. Implementations must not log the raw token at error level.
type Sender interface {
	SendActivationEmail(ctx context.Context, toEmail, plaintextToken string) error
}

// Config is built from YAML + env (secrets via env in production).
type Config struct {
	Logger *slog.Logger

	FrontendBaseURL string // link target host, e.g. https://kanasensei.ru
	SMTPHost        string // empty ⇒ logSender only (no network send)
	SMTPPort        int    // default 587 if SMTPHost is set and port is 0
	SMTPUsername    string
	SMTPPassword    string
	SMTPFrom        string // required when SMTPHost is non-empty ("Name <noreply@example.com>")
}

// ActivationURL builds the SPA link the user opens to finish signup.
func ActivationURL(frontendBaseURL, plaintextToken string) string {
	base := strings.TrimRight(strings.TrimSpace(frontendBaseURL), "/")
	return base + "/activate?token=" + url.QueryEscape(plaintextToken)
}

// New returns an SMTP-backed sender when SMTPHost is set, otherwise a logger-only sender.
func New(cfg Config) (Sender, error) {
	if cfg.Logger == nil {
		return nil, errors.New("mailer.Config.Logger is required")
	}

	frontend := strings.TrimSpace(cfg.FrontendBaseURL)
	if frontend == "" {
		frontend = "http://localhost:5173"
	}

	if strings.TrimSpace(cfg.SMTPHost) == "" {
		return &logSender{logger: cfg.Logger, frontendBase: frontend}, nil
	}

	if strings.TrimSpace(cfg.SMTPFrom) == "" {
		return nil, fmt.Errorf("mailer: SMTPFrom is required when SMTPHost is set")
	}

	port := cfg.SMTPPort
	if port <= 0 {
		port = 587
	}

	return &smtpSender{
		addr:           fmt.Sprintf("%s:%d", strings.TrimSpace(cfg.SMTPHost), port),
		host:           strings.TrimSpace(cfg.SMTPHost),
		authUser:       cfg.SMTPUsername,
		authPass:       cfg.SMTPPassword,
		from:           strings.TrimSpace(cfg.SMTPFrom),
		frontendBase:   frontend,
		logger:         cfg.Logger,
	}, nil
}

type logSender struct {
	logger       *slog.Logger
	frontendBase string
}

func (s *logSender) SendActivationEmail(ctx context.Context, toEmail, plaintextToken string) error {
	_ = ctx
	link := ActivationURL(s.frontendBase, plaintextToken)
	s.logger.Info("mailer (SMTP disabled): activation link generated",
		"to", toEmail,
		"link", link,
	)
	return nil
}

type smtpSender struct {
	addr           string
	host           string
	authUser       string
	authPass       string
	from           string
	frontendBase   string
	logger         *slog.Logger
}

func (s *smtpSender) SendActivationEmail(ctx context.Context, toEmail, plaintextToken string) error {
	_ = ctx
	link := ActivationURL(s.frontendBase, plaintextToken)

	subject := "Activate your Kana Sensei account"
	body := "Open this link in your browser to activate your account:\r\n\r\n" + link + "\r\n"
	msg := "From: " + s.from + "\r\n" +
		"To: " + toEmail + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" +
		body

	auth := smtp.PlainAuth("", s.authUser, s.authPass, s.host)

	err := smtp.SendMail(s.addr, auth, s.from, []string{toEmail}, []byte(msg))
	if err != nil {
		s.logger.Error("smtp send activation email failed",
			"to", toEmail,
			"err", err,
		)
		return fmt.Errorf("send activation email: %w", err)
	}

	s.logger.Info("activation email sent", "to", toEmail)
	return nil
}
