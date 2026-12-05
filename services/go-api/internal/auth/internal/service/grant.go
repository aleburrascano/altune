package service

import (
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/ports"
	"context"
	"errors"
	"fmt"
	"time"
)

func (s *Service) issue(ctx context.Context, tx ports.Tx, user domain.User, method domain.Method, c Client) (TokenGrant, error) {
	now := s.Now().UTC()
	session := domain.Session{
		ID: domain.SessionID(s.IDs.NewString()), UserID: user.ID, AAL: domain.AAL1,
		UserAgent: c.UserAgent, IP: c.IP, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Sessions().Create(ctx, session); err != nil {
		return TokenGrant{}, fmt.Errorf("auth: create session: %w", err)
	}
	refresh := domain.RefreshToken{
		Token: s.Secrets.RefreshToken(), UserID: user.ID, SessionID: session.ID, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.RefreshTokens().Create(ctx, refresh); err != nil {
		return TokenGrant{}, fmt.Errorf("auth: create refresh token: %w", err)
	}
	user.LastSignInAt = &now
	if err := tx.Users().Save(ctx, user); err != nil {
		return TokenGrant{}, fmt.Errorf("auth: record sign-in: %w", err)
	}
	if err := tx.Sessions().AddClaim(ctx, session.ID, method, now); err != nil {
		return TokenGrant{}, fmt.Errorf("auth: record method: %w", err)
	}
	return s.grant(ctx, tx, user, session, refresh.Token)
}

func (s *Service) grant(ctx context.Context, tx ports.Tx, user domain.User, session domain.Session, refresh domain.Token) (TokenGrant, error) {
	now := s.Now().UTC()
	methods, err := tx.Sessions().Claims(ctx, session.ID)
	if err != nil {
		return TokenGrant{}, fmt.Errorf("auth: session methods: %w", err)
	}
	identities, err := tx.Identities().ByUser(ctx, user.ID)
	if err != nil {
		return TokenGrant{}, fmt.Errorf("auth: identities: %w", err)
	}
	user.Identities = identities
	expires := now.Add(s.Settings.AccessTTL)
	signed, err := s.Signer.Sign(domain.AccessClaims{
		Subject: user.ID, Audience: user.Aud, Issuer: s.Settings.Issuer, IssuedAt: now, ExpiresAt: expires,
		Email: user.Email, AppMeta: user.AppMeta, UserMeta: user.UserMeta, Role: user.Role,
		AAL: session.AAL, Methods: methods, SessionID: session.ID, Anonymous: user.IsAnonymous,
	})
	if err != nil {
		return TokenGrant{}, fmt.Errorf("auth: sign access token: %w", err)
	}
	return TokenGrant{
		AccessToken: signed, ExpiresAt: expires, ExpiresIn: int(s.Settings.AccessTTL.Seconds()),
		RefreshToken: refresh, User: user,
	}, nil
}

func (s *Service) loadUser(ctx context.Context, tx ports.Tx, id domain.UserID) (domain.User, error) {
	user, err := tx.Users().ByID(ctx, id)
	if err != nil {
		return domain.User{}, userLookupFailed(err)
	}
	identities, err := tx.Identities().ByUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("auth: load identities: %w", err)
	}
	user.Identities = identities
	return user, nil
}

func userLookupFailed(err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Reject(domain.KindUserNotFound, "User not found")
	}
	return fmt.Errorf("auth: load user: %w", err)
}

func (s *Service) sessionValid(session domain.Session, refreshedAt time.Time) bool {
	now := s.Now()
	if session.NotAfter != nil && now.After(*session.NotAfter) {
		return false
	}
	if s.Settings.SessionTimebox > 0 && now.After(session.CreatedAt.Add(s.Settings.SessionTimebox)) {
		return false
	}
	if s.Settings.SessionInactivity > 0 && now.After(session.LastRefreshedAt(refreshedAt).Add(s.Settings.SessionInactivity)) {
		return false
	}
	return true
}
