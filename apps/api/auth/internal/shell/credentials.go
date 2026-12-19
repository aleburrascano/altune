package shell

import (
	"altune/api/auth/internal/core"
	"altune/api/auth/internal/ports"
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

const (
	maxPasswordBytes = 72
	maxEmailLength   = 255
)

const invalidLogin = "Invalid login credentials"

func normalizeEmail(raw string) (core.Email, error) {
	if raw == "" {
		return "", core.Reject(core.KindValidation, "An email address is required")
	}
	if len(raw) > maxEmailLength {
		return "", core.Reject(core.KindValidation, "An email address is too long")
	}
	addr, err := mail.ParseAddress(raw)
	if err != nil || addr.Address != raw || !strings.Contains(raw, "@") {
		return "", core.Reject(core.KindValidation, "Unable to validate email address: invalid format")
	}
	return core.Email(strings.ToLower(raw)), nil
}

type Credentials struct {
	Deps
	passwords *Passwords
	sessions  *Sessions
}

func (s *Credentials) SignInPassword(ctx context.Context, rawEmail, password string, c Client) (TokenGrant, error) {
	if rawEmail == "" || password == "" {
		return TokenGrant{}, core.Reject(core.KindValidation, "missing email or phone")
	}
	email := core.Email(strings.ToLower(rawEmail))
	var grant TokenGrant
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		user, err := tx.Users().ByEmail(ctx, s.Settings.Audience, email)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return fmt.Errorf("auth: find user: %w", err)
		}
		if !s.passwords.passwordMatches(user.PasswordHash, password) {
			return core.Reject(core.KindInvalidCredentials, invalidLogin)
		}
		if user.Banned(s.Now()) {
			return core.Reject(core.KindBanned, "User is banned")
		}
		if !user.Confirmed() {
			return core.Reject(core.KindEmailNotConfirmed, "Email not confirmed")
		}
		grant, err = s.sessions.issue(ctx, tx, user, core.MethodPassword, c)
		return err
	})
	if err != nil {
		return TokenGrant{}, wrapStore(err)
	}
	grant.WeakPassword, _ = s.passwords.weaknesses(password)
	return grant, nil
}

func wrapStore(err error) error {
	if _, ok := core.KindOf(err); ok {
		return err
	}
	return fmt.Errorf("auth: %w", err)
}
