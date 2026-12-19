package shell

import (
	"altune/api/auth/internal/core"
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

func hashOTP(email core.Email, otp string) core.TokenHash {
	sum := sha256.Sum224([]byte(string(email) + otp))
	return core.TokenHash(fmt.Sprintf("%x", sum))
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
		return core.Reject(core.KindEmailRateLimited, fmt.Sprintf("For security purposes, you can only request this after %d seconds.", seconds))
	}
	return nil
}

func (s *Links) linkMail(kind core.OneTimeKind, to core.Email, token core.TokenHash, otp, redirect string) ports.Mail {
	subject, intro, action, linkType := recoverySubj, recoveryIntro, recoveryAction, typeRecovery
	if kind == core.OneTimeConfirmation {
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
	user     core.User
	kind     core.OneTimeKind
	pkce     bool
	redirect string
}

func withLinkToken(user core.User, kind core.OneTimeKind, token core.TokenHash, at time.Time) core.User {
	switch kind {
	case core.OneTimeRecovery:
		user.RecoveryToken, user.RecoverySentAt = token, &at
	case core.OneTimeConfirmation:
		user.ConfirmationToken, user.ConfirmationSentAt = token, &at
	}
	return user
}

func (s *Links) sendLink(ctx context.Context, tx ports.Tx, req linkRequest) (core.User, error) {
	user := req.user
	now := s.Now().UTC()
	otp := s.Secrets.OTP(otpDigits)
	hash := hashOTP(user.Email, otp)
	stored := hash
	if req.pkce {
		stored = core.TokenHash(pkcePrefix + string(hash))
	}
	user = withLinkToken(user, req.kind, stored, now)
	if err := tx.Users().Save(ctx, user); err != nil {
		return user, fmt.Errorf("auth: save link token: %w", err)
	}
	if err := tx.OneTimeTokens().Replace(ctx, core.OneTimeToken{UserID: user.ID, Kind: req.kind, Hash: stored, RelatesTo: user.Email}); err != nil {
		return user, fmt.Errorf("auth: store one-time token: %w", err)
	}
	mail := s.linkMail(req.kind, user.Email, stored, otp, s.redirects.RedirectTarget(req.redirect))
	if err := s.Mailer.Send(ctx, mail); err != nil {
		return user, fmt.Errorf("auth: send mail: %w", err)
	}
	return user, nil
}
