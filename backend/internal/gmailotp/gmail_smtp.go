package gmailotp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"
)

// GenerateSixDigitOTP creates a cryptographically random 6-digit verification code.
func GenerateSixDigitOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// HashOTP computes a SHA-256 hex digest of an email + OTP code pair so raw OTPs are never persisted in PostgreSQL.
func HashOTP(email, code string) string {
	norm := strings.ToLower(strings.TrimSpace(email)) + ":" + strings.TrimSpace(code)
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

// SMTPConfig holds explicit SMTP server settings configured by the Super Admin for registration OTP emails.
type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

// loginAuth implements SMTP AUTH LOGIN for servers (such as cPanel/Exim or Office365) that prefer LOGIN over PLAIN.
type loginAuth struct {
	username, password string
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(strings.TrimSpace(string(fromServer)))
	switch {
	case strings.Contains(prompt, "username"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "password"):
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("unexpected SMTP LOGIN challenge: %s", string(fromServer))
	}
}

// SendRegistrationOTPEmail sends a 6-digit verification OTP code using explicit Super Admin SMTP settings
// (or JOBTEX_SMTP_* environment overrides). It never falls back to a personal user's Gmail IMAP inbox.
func SendRegistrationOTPEmail(ctx context.Context, cfg SMTPConfig, recipientEmail, recipientName, code string) error {
	smtpHost := strings.TrimSpace(cfg.Host)
	smtpPort := strings.TrimSpace(cfg.Port)
	smtpUser := strings.TrimSpace(cfg.Username)
	smtpPass := strings.TrimSpace(cfg.Password)
	fromAddr := strings.TrimSpace(cfg.From)

	if smtpHost == "" {
		smtpHost = strings.TrimSpace(os.Getenv("JOBTEX_SMTP_HOST"))
	}
	if smtpPort == "" {
		smtpPort = strings.TrimSpace(os.Getenv("JOBTEX_SMTP_PORT"))
	}
	if smtpUser == "" {
		smtpUser = strings.TrimSpace(os.Getenv("JOBTEX_SMTP_USER"))
	}
	if smtpPass == "" {
		smtpPass = strings.TrimSpace(os.Getenv("JOBTEX_SMTP_PASS"))
	}
	if fromAddr == "" {
		fromAddr = strings.TrimSpace(os.Getenv("JOBTEX_SMTP_FROM"))
	}
	if smtpPort == "" && smtpHost != "" {
		smtpPort = "587"
	}
	if fromAddr == "" {
		fromAddr = smtpUser
	}
	if smtpHost == "" || smtpUser == "" || smtpPass == "" {
		return errors.New("SMTP Email for User Registration OTP is not configured yet — ask the Super Admin to configure an SMTP server in Super Admin Console (/superadmin)")
	}
	recipientEmail = strings.TrimSpace(recipientEmail)
	if recipientEmail == "" || !strings.Contains(recipientEmail, "@") {
		return errors.New("valid recipient email is required")
	}
	if strings.TrimSpace(recipientName) == "" {
		recipientName = "there"
	}

	// Generous timeouts to accommodate cPanel/Exim anti-spam greetpause banners (often 8-15s).
	addr := net.JoinHostPort(smtpHost, smtpPort)
	dialer := &net.Dialer{Timeout: 20 * time.Second}
	var conn net.Conn
	var err error
	if smtpPort == "465" {
		tlsDialer := &tls.Dialer{
			NetDialer: dialer,
			Config:    &tls.Config{ServerName: smtpHost, MinVersion: tls.VersionTLS12},
		}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("connect to SMTP server %s: %w", addr, err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(45 * time.Second))
	}

	cl, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("SMTP client init failed: %w", err)
	}
	defer cl.Close()

	if smtpPort != "465" {
		if ok, _ := cl.Extension("STARTTLS"); ok {
			if err := cl.StartTLS(&tls.Config{ServerName: smtpHost, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("SMTP STARTTLS failed: %w", err)
			}
		}
	}
	if err := cl.Auth(smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)); err != nil {
		if loginErr := cl.Auth(&loginAuth{username: smtpUser, password: smtpPass}); loginErr != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}
	if err := cl.Mail(fromAddr); err != nil {
		return fmt.Errorf("SMTP MAIL FROM failed: %w", err)
	}
	if err := cl.Rcpt(recipientEmail); err != nil {
		return fmt.Errorf("SMTP RCPT TO failed: %w", err)
	}
	wc, err := cl.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA failed: %w", err)
	}
	subject := "Your Jobtex-Finder Registration Verification Code: " + code
	msgID := fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), code, smtpHost)
	body := fmt.Sprintf("From: Jobtex-Finder <%s>\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"Date: %s\r\n"+
		"Message-ID: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n"+
		"\r\n"+
		"Hi %s,\r\n\r\n"+
		"Your 6-digit Jobtex-Finder registration verification code is:\r\n\r\n"+
		"    %s\r\n\r\n"+
		"This code expires in 10 minutes. Enter it on the registration screen to activate your isolated Jobtex-Finder workspace.\r\n\r\n"+
		"If you did not request this account, you can safely ignore this email.\r\n",
		fromAddr, recipientEmail, subject, time.Now().UTC().Format(time.RFC1123Z), msgID, recipientName, code)
	if _, err := wc.Write([]byte(body)); err != nil {
		_ = wc.Close()
		return fmt.Errorf("write SMTP message failed: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("finish SMTP DATA failed: %w", err)
	}
	_ = cl.Quit()
	return nil
}
