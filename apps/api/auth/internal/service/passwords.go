package service

import (
	"altune/api/auth/internal/domain"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

type Passwords struct {
	Deps
	dummyHash []byte
}

func (s *Passwords) checkStrength(password string) error {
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

func (s *Passwords) weaknesses(password string) ([]string, []string) {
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

func (s *Passwords) passwordMatches(hash, password string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *Passwords) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("auth: hash password: %w", err)
	}
	return string(hash), nil
}
