package service

import (
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/ports"
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxPasswordBytes = 72
	maxEmailLength   = 255
)

const invalidLogin = "Invalid login credentials"

func normalizeEmail(raw string) (domain.Email, error) {
	if raw == "" {
		return "", domain.Reject(domain.KindValidation, "An email address is required")
	}
	if len(raw) > maxEmailLength {
		return "", domain.Reject(domain.KindValidation, "An email address is too long")
	}
	addr, err := mail.ParseAddress(raw)
	if err != nil || addr.Address != raw || !strings.Contains(raw, "@") {
		return "", domain.Reject(domain.KindValidation, "Unable to validate email address: invalid format")
	}
	return domain.Email(strings.ToLower(raw)), nil
}

func (s *Service) checkStrength(password string) error {
	if len(password) > maxPasswordBytes {
		return domain.Reject(domain.KindValidation, fmt.Sprintf("Password cannot be longer than %d characters", maxPasswordBytes))
	}
	reasons, messages := s.weaknesses(password)
	if len(reasons) == 0 {
		return nil
	}
	rejection := domain.Reject(domain.KindWeakPassword, strings.Join(messages, " "))
	rejection.Reasons = reasons
	return rejection
}

func (s *Service) weaknesses(password string) ([]string, []string) {
	var reasons, messages []string
	if utf8.RuneCountInString(password) < s.Settings.PasswordMinLength {
		reasons = append(reasons, "length")
		messages = append(messages, fmt.Sprintf("Password should be at least %d characters.", s.Settings.PasswordMinLength))
	}
	for _, group := range s.Settings.PasswordRequired {
		if group != "" && !strings.ContainsAny(password, group) {
			reasons = append(reasons, "characters")
			messages = append(messages, fmt.Sprintf("Password should contain at least one character of each: %s.", strings.Join(s.Settings.PasswordRequired, ", ")))
			break
		}
	}
	return reasons, messages
}

func (s *Service) passwordMatches(hash, password string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *Service) SignInPassword(ctx context.Context, rawEmail, password string, c Client) (TokenGrant, error) {
	if rawEmail == "" || password == "" {
		return TokenGrant{}, domain.Reject(domain.KindValidation, "missing email or phone")
	}
	email := domain.Email(strings.ToLower(rawEmail))
	var grant TokenGrant
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		user, err := tx.Users().ByEmail(ctx, s.Settings.Audience, email)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return fmt.Errorf("auth: find user: %w", err)
		}
		if !s.passwordMatches(user.PasswordHash, password) {
			return domain.Reject(domain.KindInvalidCredentials, invalidLogin)
		}
		if user.Banned(s.Now()) {
			return domain.Reject(domain.KindBanned, "User is banned")
		}
		if !user.Confirmed() {
			return domain.Reject(domain.KindEmailNotConfirmed, "Email not confirmed")
		}
		grant, err = s.issue(ctx, tx, user, domain.MethodPassword, c)
		return err
	})
	if err != nil {
		return TokenGrant{}, wrapStore(err)
	}
	grant.WeakPassword, _ = s.weaknesses(password)
	return grant, nil
}

func wrapStore(err error) error {
	if _, ok := domain.KindOf(err); ok {
		return err
	}
	return fmt.Errorf("auth: %w", err)
}
