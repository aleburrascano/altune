package httpserver

import (
	"altune/api/shared/apierror"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const maxVersionPartDigits = 6

type appVersion [3]int

type CodeSpelling struct {
	header  string
	minimum appVersion
	enabled bool
}

type spellingKey struct{}

func NewCodeSpelling(header, minimum string) (CodeSpelling, error) {
	if minimum == "" {
		return CodeSpelling{}, nil
	}
	if header == "" {
		return CodeSpelling{}, errors.New("code spelling: a version header name is required")
	}
	v, ok := parseVersion(minimum)
	if !ok {
		return CodeSpelling{}, fmt.Errorf("code spelling: minimum app version %q is not MAJOR.MINOR.PATCH", minimum)
	}
	return CodeSpelling{header: header, minimum: v, enabled: true}, nil
}

func (c CodeSpelling) Middleware(next http.Handler) http.Handler {
	if !c.enabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c.acceptsCurrent(r.Header.Get(c.header)) {
			r = r.WithContext(context.WithValue(r.Context(), spellingKey{}, apierror.SpellingCurrent))
		}
		next.ServeHTTP(w, r)
	})
}

func (c CodeSpelling) acceptsCurrent(header string) bool {
	_, rest, found := strings.Cut(header, "/")
	if !found {
		return false
	}
	token, _, _ := strings.Cut(rest, " ")
	v, ok := parseVersion(token)
	return ok && !v.before(c.minimum)
}

func spellingOf(ctx context.Context) apierror.Spelling {
	if s, ok := ctx.Value(spellingKey{}).(apierror.Spelling); ok {
		return s
	}
	return apierror.SpellingLegacy
}

func parseVersion(s string) (appVersion, bool) {
	parts := strings.Split(s, ".")
	var v appVersion
	if len(parts) != len(v) {
		return v, false
	}
	for i, p := range parts {
		if p == "" || len(p) > maxVersionPartDigits {
			return v, false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return v, false
			}
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func (v appVersion) before(other appVersion) bool {
	for i := range v {
		if v[i] != other[i] {
			return v[i] < other[i]
		}
	}
	return false
}
