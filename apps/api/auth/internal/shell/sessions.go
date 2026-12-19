package shell

import (
	"altune/api/auth/internal/core"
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

func (s *Sessions) issue(ctx context.Context, tx ports.Tx, user core.User, method core.Method, c Client) (TokenGrant, error) {
	now := s.Now().UTC()
	session := core.Session{
		ID: core.SessionID(s.IDs.NewString()), UserID: user.ID, AAL: core.AAL1,
		UserAgent: c.UserAgent, IP: c.IP, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Sessions().Create(ctx, session); err != nil {
		return TokenGrant{}, fmt.Errorf("auth: create session: %w", err)
	}
	refresh := core.RefreshToken{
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

func (s *Sessions) grant(ctx context.Context, tx ports.Tx, user core.User, session core.Session, refresh core.Token) (TokenGrant, error) {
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
	signed, err := s.Signer.Sign(core.AccessClaims{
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

func (s *Sessions) loadUser(ctx context.Context, tx ports.Tx, id core.UserID) (core.User, error) {
	user, err := tx.Users().ByID(ctx, id)
	if err != nil {
		return core.User{}, userLookupFailed(err)
	}
	identities, err := tx.Identities().ByUser(ctx, id)
	if err != nil {
		return core.User{}, fmt.Errorf("auth: load identities: %w", err)
	}
	user.Identities = identities
	return user, nil
}

func userLookupFailed(err error) error {
	if errors.Is(err, core.ErrNotFound) {
		return core.Reject(core.KindUserNotFound, "User not found")
	}
	return fmt.Errorf("auth: load user: %w", err)
}

func (s *Sessions) sessionValid(session core.Session, refreshedAt time.Time) bool {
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
		return TokenGrant{}, core.Reject(core.KindValidation, "Refresh token is not valid")
	}
	var out refreshOutcome
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		var err error
		out, err = s.rotate(ctx, tx, core.Token(raw), c)
		return err
	})
	if err != nil {
		return TokenGrant{}, wrapStore(err)
	}
	if out.reused {
		return TokenGrant{}, core.Reject(core.KindRefreshAlreadyUsed, "Invalid Refresh Token: Already Used")
	}
	return out.grant, nil
}

func (s *Sessions) rotate(ctx context.Context, tx ports.Tx, raw core.Token, c Client) (refreshOutcome, error) {
	token, err := tx.RefreshTokens().Lock(ctx, raw)
	if errors.Is(err, core.ErrNotFound) {
		return refreshOutcome{}, core.Reject(core.KindRefreshNotFound, "Invalid Refresh Token: Refresh Token Not Found")
	}
	if err != nil {
		return refreshOutcome{}, fmt.Errorf("lock refresh token: %w", err)
	}
	user, err := s.loadUser(ctx, tx, token.UserID)
	if err != nil {
		return refreshOutcome{}, err
	}
	if user.Banned(s.Now()) {
		return refreshOutcome{}, core.Reject(core.KindBanned, "Invalid Refresh Token: User Banned")
	}
	session, err := tx.Sessions().ByID(ctx, token.SessionID)
	if errors.Is(err, core.ErrNotFound) || token.SessionID == "" {
		return refreshOutcome{}, core.Reject(core.KindSessionNotFound, "Invalid Refresh Token: No Valid Session Found")
	}
	if err != nil {
		return refreshOutcome{}, fmt.Errorf("load session: %w", err)
	}
	if !s.sessionValid(session, token.UpdatedAt) {
		return refreshOutcome{}, core.Reject(core.KindSessionExpired, "Invalid Refresh Token: Session Expired (Inactivity)")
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

func (s *Sessions) replayed(ctx context.Context, tx ports.Tx, token core.RefreshToken, session core.Session) (core.Token, bool, error) {
	if !token.Revoked {
		return "", false, nil
	}
	active, err := tx.RefreshTokens().Active(ctx, session.ID)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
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

func (s *Sessions) nextToken(ctx context.Context, tx ports.Tx, token core.RefreshToken, session core.Session) (core.Token, bool, error) {
	now := s.Now().UTC()
	replay, reused, err := s.replayed(ctx, tx, token, session)
	if err != nil || reused || replay != "" {
		return replay, reused, err
	}
	if err := tx.RefreshTokens().Revoke(ctx, token.ID, now); err != nil {
		return "", false, fmt.Errorf("revoke refresh token: %w", err)
	}
	child := core.RefreshToken{
		Token: s.Secrets.RefreshToken(), UserID: token.UserID, SessionID: session.ID, Parent: token.Token, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.RefreshTokens().Create(ctx, child); err != nil {
		return "", false, fmt.Errorf("create refresh token: %w", err)
	}
	return child.Token, false, nil
}
