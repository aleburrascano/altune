package service

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	pkcePrefix     = "pkce_"
	verifyPath     = "/auth/v1/verify"
	typeSignup     = "signup"
	typeRecovery   = "recovery"
	typeEmail      = "email"
	recoverySubj   = "Reset your password"
	signupSubj     = "Confirm your email address"
	recoveryIntro  = "Follow this link to reset the password for your account:"
	signupIntro    = "Follow this link to confirm your email address:"
	recoveryAction = "Reset Password"
	signupAction   = "Confirm your email"
)

func hashOTP(email domain.Email, otp string) domain.TokenHash {
	sum := sha256.Sum224([]byte(string(email) + otp))
	return domain.TokenHash(fmt.Sprintf("%x", sum))
}

type Links struct {
	Deps
	redirects *Redirects
}

func (s *Links) throttled(sentAt *time.Time) error {
	if sentAt == nil || s.Settings.EmailMinInterval <= 0 {
		return nil
	}
	next := sentAt.Add(s.Settings.EmailMinInterval)
	if next.After(s.Now()) {
		seconds := int(next.Sub(s.Now()).Seconds()) + 1
		return domain.Reject(domain.KindEmailRateLimited, fmt.Sprintf("For security purposes, you can only request this after %d seconds.", seconds))
	}
	return nil
}

func (s *Links) linkMail(kind domain.OneTimeKind, to domain.Email, token domain.TokenHash, otp, redirect string) ports.Mail {
	subject, intro, action, linkType := recoverySubj, recoveryIntro, recoveryAction, typeRecovery
	if kind == domain.OneTimeConfirmation {
		subject, intro, action, linkType = signupSubj, signupIntro, signupAction, typeSignup
	}
	query := "token=" + url.QueryEscape(string(token)) + "&type=" + url.QueryEscape(linkType) + "&redirect_to=" + url.QueryEscape(redirect)
	link := strings.TrimRight(s.Settings.ExternalURL, "/") + verifyPath + "?" + query
	text := fmt.Sprintf("%s\n\n%s\n\nOr enter this code: %s\n", intro, link, otp)
	html := fmt.Sprintf("<h2>%s</h2><p>%s</p><p><a href=%q>%s</a></p><p>Or enter this code: %s</p>",
		action, intro, link, action, otp)
	return ports.Mail{To: to, Subject: subject, Text: text, HTML: html}
}

type linkRequest struct {
	user     domain.User
	kind     domain.OneTimeKind
	pkce     bool
	redirect string
}

func withLinkToken(user domain.User, kind domain.OneTimeKind, token domain.TokenHash, at time.Time) domain.User {
	switch kind {
	case domain.OneTimeRecovery:
		user.RecoveryToken, user.RecoverySentAt = token, &at
	case domain.OneTimeConfirmation:
		user.ConfirmationToken, user.ConfirmationSentAt = token, &at
	}
	return user
}

func (s *Links) sendLink(ctx context.Context, tx ports.Tx, req linkRequest) (domain.User, error) {
	user := req.user
	now := s.Now().UTC()
	otp := s.Secrets.OTP(otpDigits)
	hash := hashOTP(user.Email, otp)
	stored := hash
	if req.pkce {
		stored = domain.TokenHash(pkcePrefix + string(hash))
	}
	user = withLinkToken(user, req.kind, stored, now)
	if err := tx.Users().Save(ctx, user); err != nil {
		return user, fmt.Errorf("auth: save link token: %w", err)
	}
	if err := tx.OneTimeTokens().Replace(ctx, domain.OneTimeToken{UserID: user.ID, Kind: req.kind, Hash: stored, RelatesTo: user.Email}); err != nil {
		return user, fmt.Errorf("auth: store one-time token: %w", err)
	}
	mail := s.linkMail(req.kind, user.Email, stored, otp, s.redirects.RedirectTarget(req.redirect))
	if err := s.Mailer.Send(ctx, mail); err != nil {
		return user, fmt.Errorf("auth: send mail: %w", err)
	}
	return user, nil
}
