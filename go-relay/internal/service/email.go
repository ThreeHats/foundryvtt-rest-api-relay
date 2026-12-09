package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/rs/zerolog/log"
)

// tokenFingerprint returns the first 8 characters of the SHA-256 of a token. It
// is the prefix of the hash the database holds, thus an operator can find the
// row. It cannot give the token back.
func tokenFingerprint(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])[:8]
}

// extractEmailAddress returns the addr from "Name <addr>", or the input as-is.
func extractEmailAddress(from string) string {
	addr, err := mail.ParseAddress(from)
	if err != nil {
		return from
	}
	return addr.Address
}

// SendVerificationEmail does nothing when SMTP is not configured. The token is
// a credential, thus it never goes to the log.
func SendVerificationEmail(cfg *config.Config, to, verifyToken string) {
	if cfg.SMTPHost == "" {
		log.Warn().Str("email", to).Str("tokenFingerprint", tokenFingerprint(verifyToken)).
			Msg("SMTP is not configured. The relay did not send the verification message")
		return
	}

	verifyURL := fmt.Sprintf("%s/auth/verify?token=%s", cfg.FrontendURL, verifyToken)

	subject := "Verify Your Email Address"
	body := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
  <h2>Verify Your Email</h2>
  <p>Thanks for registering! Please verify your email address by clicking the link below:</p>
  <p><a href="%s" style="background: #4CAF50; color: white; padding: 10px 20px; text-decoration: none; border-radius: 4px;">Verify Email</a></p>
  <p>This link expires in 24 hours.</p>
  <p>If you didn't create an account, you can safely ignore this email.</p>
</body>
</html>`, verifyURL)

	msg := strings.Join([]string{
		fmt.Sprintf("From: %s", cfg.SMTPFrom),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	var auth smtp.Auth
	if cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	}

	go func() {
		var lastErr error
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*2) * time.Second)
			}
			if err := smtp.SendMail(addr, auth, extractEmailAddress(cfg.SMTPFrom), []string{to}, []byte(msg)); err != nil {
				lastErr = err
				log.Warn().Err(err).Int("attempt", attempt+1).Str("to", to).Msg("Failed to send verification email, retrying...")
				continue
			}
			log.Info().Str("to", to).Msg("Verification email sent")
			return
		}
		log.Error().Err(lastErr).Str("to", to).Msg("Failed to send verification email after 3 attempts")
	}()
}

// PasswordResetURL returns the reset link for a base URL. A slash at the end
// of the base URL has no effect.
func PasswordResetURL(baseURL, resetToken string) string {
	return fmt.Sprintf("%s?reset-token=%s", strings.TrimRight(baseURL, "/"), resetToken)
}

// SendPasswordResetEmail sends no mail when SMTP is not configured. The token
// is a credential, thus it goes to the log only with LOG_PASSWORD_RESET_LINK=true.
//
// baseURL is the origin of the link. The caller selects it, because the link
// gives the reset token to that origin. The forgot-password route has no
// authentication, thus it must give cfg.FrontendURL and never a value from the
// request. Only a caller with an authenticated admin session can give the host
// of the request. The mail and the log line show the same link.
func SendPasswordResetEmail(cfg *config.Config, baseURL, to, resetToken string) {
	resetURL := PasswordResetURL(baseURL, resetToken)

	if cfg.SMTPHost == "" {
		// The link is a credential, thus it goes to the log only when the
		// operator asks for it. 3.x always logged it.
		if config.EnvBool("LOG_PASSWORD_RESET_LINK", false) {
			log.Warn().Str("email", to).Str("resetURL", resetURL).
				Msg("SMTP is not configured. LOG_PASSWORD_RESET_LINK is on: give this password reset link to the user")
			return
		}
		log.Warn().Str("email", to).Str("tokenFingerprint", tokenFingerprint(resetToken)).
			Msg("SMTP is not configured. The relay did not send the password reset message. Set LOG_PASSWORD_RESET_LINK=true to write the link to the log")
		return
	}

	subject := "Password Reset Request"
	body := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
  <h2>Password Reset</h2>
  <p>You requested a password reset. Click the link below to reset your password:</p>
  <p><a href="%s" style="background: #4CAF50; color: white; padding: 10px 20px; text-decoration: none; border-radius: 4px;">Reset Password</a></p>
  <p>This link expires in 1 hour.</p>
  <p>If you didn't request this, you can safely ignore this email.</p>
</body>
</html>`, resetURL)

	msg := strings.Join([]string{
		fmt.Sprintf("From: %s", cfg.SMTPFrom),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	var auth smtp.Auth
	if cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	}

	go func() {
		var lastErr error
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*2) * time.Second) // 2s, 4s backoff
			}
			if err := smtp.SendMail(addr, auth, extractEmailAddress(cfg.SMTPFrom), []string{to}, []byte(msg)); err != nil {
				lastErr = err
				log.Warn().Err(err).Int("attempt", attempt+1).Str("to", to).Msg("Failed to send password reset email, retrying...")
				continue
			}
			log.Info().Str("to", to).Msg("Password reset email sent")
			return
		}
		log.Error().Err(lastErr).Str("to", to).Msg("Failed to send password reset email after 3 attempts")
	}()
}
