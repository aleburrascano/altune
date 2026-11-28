package domain

import (
	"context"
)

type TokenSource interface {
	Token(ctx context.Context) (string, error)
	Invalidate(rejected string)
	Refreshes() bool
}

type StaticTokenSource string

func (s StaticTokenSource) Token(context.Context) (string, error) {
	if s == "" {
		return "", ErrNoToken
	}
	return string(s), nil
}

func (StaticTokenSource) Invalidate(string) {}

func (StaticTokenSource) Refreshes() bool { return false }
