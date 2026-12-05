package randomcodes

import (
	"altune/go-api/internal/auth/internal/domain"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"math/big"
	"strings"
)

type Generator struct{}

const (
	refreshTokenLength = 12
	bitsPerBase32Char  = 5
	bitsPerByte        = 8
	decimalBase        = 10
)

func (Generator) RefreshToken() domain.Token {
	raw := make([]byte, (refreshTokenLength*bitsPerBase32Char+bitsPerByte-1)/bitsPerByte)
	if _, err := rand.Read(raw); err != nil {
		panic("auth: the system random source failed: " + err.Error())
	}
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	return domain.Token(strings.ToLower(encoded)[:refreshTokenLength])
}

func (Generator) OTP(digits int) string {
	limit := new(big.Int).Exp(big.NewInt(decimalBase), big.NewInt(int64(digits)), nil)
	n, err := rand.Int(rand.Reader, limit)
	if err != nil {
		panic("auth: the system random source failed: " + err.Error())
	}
	return fmt.Sprintf("%0*d", digits, n)
}
