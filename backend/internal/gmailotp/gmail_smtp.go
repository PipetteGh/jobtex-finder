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

// SendRegistrationOTPEmail sends a 6-digit verification OTP code over TLS SMTP (defaults to smtp.gmail.com:587
// using the system's connected Gmail App Password or JOBTEX_SMTP_* overrides).
func SendRegistrationOTPEmail(ctx context.Context, senderEmail, senderAppPassword, recipientEmail, recipientName, code string) error {
	smtpHost := strings.TrimSpace(os.Getenv("JOBTEX_SMTP_HOST"))
	smtpPort := strings.TrimSpace(os.Getenv("JOBTEX_SMTP_PORT"))
	smtpUser := strings.TrimSpace(os.Getenv("JOBTEX_SMTP_USER"))
	smtpPass := strings.TrimSpace(os.Getenv("JOBTEX_SMTP_PASS"))
	fromAddr := strings.TrimSpace(os.Getenv("JOBTEX_SMTP_FROM"))

	if smtpHost == "" {
		smtpHost = "smtp.gmail.com"
	}
	if smtpPort == "" {
		smtpPort = "587"
	}
	if smtpUser == "" {
		smtpUser = strings.TrimSpace(senderEmail)
	}
	if smtpPass == "" {
		smtpPass = NormalizeGmailAppPassword(senderAppPassword)
	}
	if fromAddr == "" {
		fromAddr = smtpUser
	}
	if smtpUser == "" || smtpPass == "" {
		return errors.New("outbound email sender is not configured — connect a Gmail App Password in Settings (or set JOBTEX_SMTP_USER / JOBTEX_SMTP_PASS) so registration OTP emails can be delivered")
	}
	recipientEmail = strings.TrimSpace(recipientEmail)
	if recipientEmail == "" || !strings.Contains(recipientEmail, "@") {
		return errors.New("valid recipient email is required")
	}
	if strings.TrimSpace(recipientName) == "" {
		recipientName = "there"
	}

	addr := net.JoinHostPort(smtpHost, smtpPort)
	dialer := &net.Dialer{Timeout: 12 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("connect to SMTP server %s: %w", addr, err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	}

	cl, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("SMTP client init failed: %w", err)
	}
	defer cl.Close()

	if ok, _ := cl.Extension("STARTTLS"); ok {
		if err := cl.StartTLS(&tls.Config{ServerName: smtpHost, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("SMTP STARTTLS failed: %w", err)
		}
	}
	if err := cl.Auth(smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)); err != nil {
		return fmt.Errorf("SMTP authentication failed: %w", err)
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
	body := fmt.Sprintf("From: Jobtex-Finder <%s>\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n"+
		"\r\n"+
		"Hi %s,\r\n\r\n"+
		"Your 6-digit Jobtex-Finder registration verification code is:\r\n\r\n"+
		"    %s\r\n\r\n"+
		"This code expires in 10 minutes. Enter it on the registration screen to activate your isolated Jobtex-Finder workspace.\r\n\r\n"+
		"If you did not request this account, you can safely ignore this email.\r\n",
		fromAddr, recipientEmail, subject, recipientName, code)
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
