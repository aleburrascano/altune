package commands

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

const (
	generatedPasswordLength = 32
	passwordAttempts        = 20
	shellSafeSymbols        = "_+-=,./~@%^"
	passwordBaseAlphabet    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

func generatePassword(requiredGroups []string) (string, error) {
	alphabet := passwordBaseAlphabet
	for _, group := range requiredGroups {
		for _, r := range group {
			if strings.ContainsRune(shellSafeSymbols, r) && !strings.ContainsRune(alphabet, r) {
				alphabet += string(r)
			}
		}
	}
	letters := []rune(alphabet)
	limit := big.NewInt(int64(len(letters)))
	for range passwordAttempts {
		out := make([]rune, generatedPasswordLength)
		for i := range out {
			n, err := rand.Int(rand.Reader, limit)
			if err != nil {
				return "", fmt.Errorf("system random source failed: %w", err)
			}
			out[i] = letters[n.Int64()]
		}
		if coversGroups(string(out), requiredGroups) {
			return string(out), nil
		}
	}
	return "", fmt.Errorf("no generated password met the %d required character groups", len(requiredGroups))
}

func coversGroups(password string, groups []string) bool {
	for _, group := range groups {
		if group != "" && !strings.ContainsAny(password, group) {
			return false
		}
	}
	return true
}
