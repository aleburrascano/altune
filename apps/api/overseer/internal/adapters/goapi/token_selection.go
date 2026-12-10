package goapi

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"strings"
)

type nullTokenSource struct{}

func (nullTokenSource) Token(context.Context) (string, error) { return "", domain.ErrNoToken }

func (nullTokenSource) Invalidate(string) {}

func (nullTokenSource) Refreshes() bool { return false }

type Credentials struct {
	Source domain.TokenSource
	Health func() (domain.CredentialHealth, bool)
}

func noHealth() (domain.CredentialHealth, bool) { return domain.CredentialHealth{}, false }

func SelectTokenSource(ctx context.Context, getenv func(string) string, clk Clock) Credentials {
	warnLegacyOperatorCredentials(ctx, getenv)
	authURL := strings.TrimSpace(getenv(envAuthURL))
	refreshTok := strings.TrimSpace(getenv(envReadOnlyRefreshToken))
	settings := RefreshSettings{GrantEmail: getenv(envReadOnlyEmail), GrantPassword: getenv(envReadOnlyPassword)}
	hasSignIn := passwordGrantComplete(settings.GrantEmail, settings.GrantPassword)

	if authURL == "" || (refreshTok == "" && !hasSignIn) {
		return staticOrNullCredentials(ctx, getenv)
	}
	store := FileRefreshTokenStore{Path: RefreshTokenPath(getenv)}
	src, err := NewRefreshingTokenSource(ctx, authURL, refreshTok, clk.Now, store, settings)
	if err != nil {
		slog.WarnContext(ctx, logRefreshSource, "mode", "refreshing", logging.KeyStatus, "invalid config, degrading to source-down", logging.KeyError, err)
		return Credentials{Source: nullTokenSource{}, Health: noHealth}
	}
	slog.InfoContext(ctx, logRefreshSource, "mode", "refreshing", "persist_path", store.Path, "password_grant", hasSignIn)
	return Credentials{Source: src, Health: func() (domain.CredentialHealth, bool) { return src.Health(), true }}
}

func staticOrNullCredentials(ctx context.Context, getenv func(string) string) Credentials {
	if token := strings.TrimSpace(getenv(envReadOnlyToken)); token != "" {
		slog.InfoContext(ctx, logRefreshSource, "mode", "static")
		return Credentials{Source: domain.StaticTokenSource(token), Health: noHealth}
	}

	slog.WarnContext(ctx, logRefreshSource, "mode", "null", logging.KeyStatus, "no read-only credentials configured, buckets degrade to source-down")
	return Credentials{Source: nullTokenSource{}, Health: noHealth}
}

func warnLegacyOperatorCredentials(ctx context.Context, getenv func(string) string) {
	for _, name := range []string{envLegacyOperatorRefreshToken, envLegacyOperatorToken} {
		if strings.TrimSpace(getenv(name)) != "" {
			slog.WarnContext(ctx, logRefreshSource, "ignored_var", name,
				logging.KeyStatus, "operator credential ignored; set the OVERSEER_GOAPI_READONLY_* vars instead")
		}
	}
}

func RefreshTokenPath(getenv func(string) string) string {
	if p := strings.TrimSpace(getenv(envReadOnlyRefreshFile)); p != "" {
		return p
	}
	return defaultRefreshTokenPath
}
