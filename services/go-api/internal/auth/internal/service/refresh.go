package service

import (
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/ports"
	"context"
	"errors"
	"fmt"
	"regexp"
)

var refreshTokenShape = regexp.MustCompile(`^[a-z2-7]{12}$`)

type refreshOutcome struct {
	grant  TokenGrant
	reused bool
}

func (s *Service) Refresh(ctx context.Context, raw string, c Client) (TokenGrant, error) {
	if !refreshTokenShape.MatchString(raw) {
		return TokenGrant{}, domain.Reject(domain.KindValidation, "Refresh token is not valid")
	}
	var out refreshOutcome
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		var err error
		out, err = s.rotate(ctx, tx, domain.Token(raw), c)
		return err
	})
	if err != nil {
		return TokenGrant{}, wrapStore(err)
	}
	if out.reused {
		return TokenGrant{}, domain.Reject(domain.KindRefreshAlreadyUsed, "Invalid Refresh Token: Already Used")
	}
	return out.grant, nil
}

func (s *Service) rotate(ctx context.Context, tx ports.Tx, raw domain.Token, c Client) (refreshOutcome, error) {
	token, err := tx.RefreshTokens().Lock(ctx, raw)
	if errors.Is(err, domain.ErrNotFound) {
		return refreshOutcome{}, domain.Reject(domain.KindRefreshNotFound, "Invalid Refresh Token: Refresh Token Not Found")
	}
	if err != nil {
		return refreshOutcome{}, fmt.Errorf("lock refresh token: %w", err)
	}
	user, err := s.loadUser(ctx, tx, token.UserID)
	if err != nil {
		return refreshOutcome{}, err
	}
	if user.Banned(s.Now()) {
		return refreshOutcome{}, domain.Reject(domain.KindBanned, "Invalid Refresh Token: User Banned")
	}
	session, err := tx.Sessions().ByID(ctx, token.SessionID)
	if errors.Is(err, domain.ErrNotFound) || token.SessionID == "" {
		return refreshOutcome{}, domain.Reject(domain.KindSessionNotFound, "Invalid Refresh Token: No Valid Session Found")
	}
	if err != nil {
		return refreshOutcome{}, fmt.Errorf("load session: %w", err)
	}
	if !s.sessionValid(session, token.UpdatedAt) {
		return refreshOutcome{}, domain.Reject(domain.KindSessionExpired, "Invalid Refresh Token: Session Expired (Inactivity)")
	}
	issued, reused, err := s.nextToken(ctx, tx, token, session)
	if err != nil || reused {
		return refreshOutcome{reused: reused}, err
	}
	if err := tx.Sessions().Touch(ctx, session.ID, s.Now().UTC(), c.UserAgent, c.IP); err != nil {
		return refreshOutcome{}, fmt.Errorf("touch session: %w", err)
	}
	grant, err := s.grant(ctx, tx, user, session, issued)
	return refreshOutcome{grant: grant}, err
}

func (s *Service) replayed(ctx context.Context, tx ports.Tx, token domain.RefreshToken, session domain.Session) (domain.Token, bool, error) {
	if !token.Revoked {
		return "", false, nil
	}
	active, err := tx.RefreshTokens().Active(ctx, session.ID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return "", false, fmt.Errorf("find active refresh token: %w", err)
	}
	if err == nil && active.Parent == token.Token {
		return active.Token, false, nil
	}
	now := s.Now().UTC()
	if !now.After(token.UpdatedAt.Add(s.Settings.RefreshReuse)) {
		return "", false, nil
	}
	if err := tx.RefreshTokens().RevokeSession(ctx, session.ID); err != nil {
		return "", false, fmt.Errorf("revoke token family: %w", err)
	}
	return "", true, nil
}

func (s *Service) nextToken(ctx context.Context, tx ports.Tx, token domain.RefreshToken, session domain.Session) (domain.Token, bool, error) {
	now := s.Now().UTC()
	replay, reused, err := s.replayed(ctx, tx, token, session)
	if err != nil || reused || replay != "" {
		return replay, reused, err
	}
	if err := tx.RefreshTokens().Revoke(ctx, token.ID, now); err != nil {
		return "", false, fmt.Errorf("revoke refresh token: %w", err)
	}
	child := domain.RefreshToken{
		Token: s.Secrets.RefreshToken(), UserID: token.UserID, SessionID: session.ID, Parent: token.Token, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.RefreshTokens().Create(ctx, child); err != nil {
		return "", false, fmt.Errorf("create refresh token: %w", err)
	}
	return child.Token, false, nil
}
