package service

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"
)

var refreshTokenShape = regexp.MustCompile(`^[a-z2-7]{12}$`)

type Sessions struct {
	Deps
}

func (s *Sessions) issue(ctx context.Context, tx ports.Tx, user domain.User, method domain.Method, c Client) (TokenGrant, error) {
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

func (s *Sessions) grant(ctx context.Context, tx ports.Tx, user domain.User, session domain.Session, refresh domain.Token) (TokenGrant, error) {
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

func (s *Sessions) loadUser(ctx context.Context, tx ports.Tx, id domain.UserID) (domain.User, error) {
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

func (s *Sessions) sessionValid(session domain.Session, refreshedAt time.Time) bool {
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

type refreshOutcome struct {
	grant  TokenGrant
	reused bool
}

func (s *Sessions) Refresh(ctx context.Context, raw string, c Client) (TokenGrant, error) {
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

func (s *Sessions) rotate(ctx context.Context, tx ports.Tx, raw domain.Token, c Client) (refreshOutcome, error) {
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

func (s *Sessions) replayed(ctx context.Context, tx ports.Tx, token domain.RefreshToken, session domain.Session) (domain.Token, bool, error) {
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

func (s *Sessions) nextToken(ctx context.Context, tx ports.Tx, token domain.RefreshToken, session domain.Session) (domain.Token, bool, error) {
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
