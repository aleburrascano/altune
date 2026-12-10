package service

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

func compileAllowList(patterns []string) ([]*regexp.Regexp, error) {
	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, pattern := range patterns {
		var b strings.Builder
		b.WriteString("^")
		for i := 0; i < len(pattern); i++ {
			switch {
			case strings.HasPrefix(pattern[i:], "**"):
				b.WriteString(".*")
				i++
			case pattern[i] == '*':
				b.WriteString("[^/]*")
			default:
				b.WriteString(regexp.QuoteMeta(string(pattern[i])))
			}
		}
		b.WriteString("$")
		re, err := regexp.Compile(b.String())
		if err != nil {
			return nil, fmt.Errorf("auth: redirect allow list entry %q: %w", pattern, err)
		}
		compiled = append(compiled, re)
	}
	return compiled, nil
}

type Redirects struct {
	Deps
	allow []*regexp.Regexp
}

func (s *Redirects) RedirectTarget(requested string) string {
	if s.redirectAllowed(requested) {
		return requested
	}
	return s.Settings.SiteURL
}

func (s *Redirects) redirectAllowed(requested string) bool {
	if requested == "" || strings.ContainsAny(requested, "\\\r\n\t ") {
		return false
	}
	target, err := url.Parse(requested)
	if err != nil || target.User != nil || target.Scheme == "" {
		return false
	}
	if site, err := url.Parse(s.Settings.SiteURL); err == nil && target.Scheme == site.Scheme && target.Host == site.Host {
		return true
	}
	withoutFragment, _, _ := strings.Cut(requested, "#")
	for _, re := range s.allow {
		if re.MatchString(withoutFragment) {
			return true
		}
	}
	return false
}

type Challenge struct {
	Value string
	S256  bool
}

func (c Challenge) Present() bool { return c.Value != "" }

var challengeShape = regexp.MustCompile(`^[a-zA-Z._~0-9-]{43,128}$`)

const challengeRequired = "PKCE flow requires code_challenge_method and code_challenge"

func ParseChallenge(value, method string) (Challenge, error) {
	if value == "" && method == "" {
		return Challenge{}, nil
	}
	if value == "" || method == "" {
		return Challenge{}, rejectValidation(challengeRequired)
	}
	if !strings.EqualFold(method, "s256") {
		return Challenge{}, rejectValidation("code_challenge_method must be s256")
	}
	if !challengeShape.MatchString(value) {
		return Challenge{}, rejectValidation("code challenge has to be between 43 and 128 characters of alphanumerics, hyphens, periods, underscores and tildes")
	}
	return Challenge{Value: value, S256: true}, nil
}

func (c Challenge) Verify(verifier string) bool {
	sum := sha256.Sum256([]byte(verifier))
	encoded := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(encoded)) == 1
}
