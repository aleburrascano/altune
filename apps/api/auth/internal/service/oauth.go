package service

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const googleName = "google"

type OAuth struct {
	Deps
	redirects *Redirects
	sessions  *Sessions
	account   *Account
}

func (s *OAuth) Authorize(ctx context.Context, provider string, challenge Challenge, redirectTo string) (string, error) {
	if !strings.EqualFold(provider, googleName) || !s.Provider.Enabled() {
		return "", rejectValidation("Unsupported provider: provider is not enabled")
	}
	if !challenge.Present() {
		return "", rejectValidation(challengeRequired)
	}
	flow := domain.FlowState{
		ID: domain.FlowID(s.IDs.NewString()), AuthCode: domain.AuthCode(s.IDs.NewString()), CodeChallenge: challenge.Value,
		Provider: googleName, Kind: domain.FlowOAuth, Referrer: s.redirects.RedirectTarget(redirectTo), CreatedAt: s.Now().UTC(),
	}
	err := s.Store.Do(ctx, func(tx ports.Tx) error { return tx.Flows().Create(ctx, flow) })
	if err != nil {
		return "", fmt.Errorf("auth: create flow state: %w", err)
	}
	return s.Provider.AuthorizeURL(flow.ID), nil
}

type CallbackInput struct {
	State            string
	Code             string
	ProviderError    string
	ProviderErrorMsg string
}

func (s *OAuth) Callback(ctx context.Context, in CallbackInput) (string, error) {
	flow, err := s.openFlow(ctx, in.State)
	if err != nil {
		return s.callbackFailure(s.Settings.SiteURL, err)
	}
	target := s.redirects.RedirectTarget(flow.Referrer)
	if in.ProviderError != "" {
		return s.callbackFailure(target, domain.Reject(domain.KindBadOAuthCallback, in.ProviderErrorMsg))
	}
	if in.Code == "" {
		return s.callbackFailure(target, domain.Reject(domain.KindBadOAuthCallback, "OAuth callback with missing authorization code missing"))
	}
	grant, err := s.Provider.Exchange(ctx, in.Code)
	if err != nil {
		return s.callbackFailure(target, domain.Reject(domain.KindUnexpected, "Unable to exchange external code"))
	}
	err = s.Store.Do(ctx, func(tx ports.Tx) error { return s.completeFlow(ctx, tx, flow, grant) })
	if err != nil {
		return s.callbackFailure(target, err)
	}
	return codeURL(target, flow.AuthCode), nil
}

func (s *OAuth) callbackFailure(target string, err error) (string, error) {
	var rejection *domain.RejectionError
	if errors.As(err, &rejection) {
		return errorRedirect(target, rejection, flowPKCE), nil
	}
	return "", wrapStore(err)
}

func (s *OAuth) openFlow(ctx context.Context, state string) (domain.FlowState, error) {
	if state == "" {
		return domain.FlowState{}, domain.Reject(domain.KindBadOAuthCallback, "OAuth state parameter missing")
	}
	var flow domain.FlowState
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		var err error
		flow, err = tx.Flows().ByID(ctx, domain.FlowID(state))
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return flow, domain.Reject(domain.KindBadOAuthState, "OAuth state not found or expired")
	}
	if err != nil {
		return flow, fmt.Errorf("find flow state: %w", err)
	}
	if flow.Kind != domain.FlowOAuth || s.flowExpired(flow) {
		return flow, domain.Reject(domain.KindBadOAuthState, "OAuth state has expired")
	}
	if flow.UserID != "" {
		return flow, domain.Reject(domain.KindBadOAuthState, "State has already been used")
	}
	return flow, nil
}

func (s *OAuth) completeFlow(ctx context.Context, tx ports.Tx, flow domain.FlowState, grant ports.ProviderGrant) error {
	user, err := s.resolveExternal(ctx, tx, grant.Profile)
	if err != nil {
		return err
	}
	if user.Banned(s.Now()) {
		return domain.Reject(domain.KindBanned, "User is banned")
	}
	issued := s.Now().UTC()
	flow.UserID, flow.ProviderToken, flow.ProviderRefresh, flow.AuthCodeIssuedAt = user.ID, grant.AccessToken, grant.RefreshToken, &issued
	if err := tx.Flows().Save(ctx, flow); err != nil {
		return fmt.Errorf("save flow state: %w", err)
	}
	return nil
}

func profileData(p ports.ProviderProfile) domain.Metadata {
	verified := "false"
	if p.EmailVerified {
		verified = "true"
	}
	fields := domain.Metadata{
		"iss": quoted("https://accounts.google.com"), "sub": quoted(string(p.Subject)), "provider_id": quoted(string(p.Subject)),
		"email": quoted(string(p.Email)), "email_verified": []byte(verified),
	}
	if p.Name != "" {
		fields["name"], fields["full_name"] = quoted(p.Name), quoted(p.Name)
	}
	if p.Picture != "" {
		fields["picture"], fields["avatar_url"] = quoted(p.Picture), quoted(p.Picture)
	}
	return fields
}

func (s *OAuth) resolveExternal(ctx context.Context, tx ports.Tx, p ports.ProviderProfile) (domain.User, error) {
	if p.Subject == "" || p.Email == "" {
		return domain.User{}, domain.Reject(domain.KindUnexpected, "Error getting user email from external provider")
	}
	p.Email = domain.Email(strings.ToLower(string(p.Email)))
	identity, err := tx.Identities().ByProvider(ctx, domain.ProviderGoogle, p.Subject)
	if err == nil {
		return s.refreshExternal(ctx, tx, identity, p)
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, fmt.Errorf("find identity: %w", err)
	}
	existing, err := tx.Users().ByEmailIdentity(ctx, s.Settings.Audience, p.Email)
	if err == nil {
		return s.linkExternal(ctx, tx, existing, p)
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, fmt.Errorf("find user by email: %w", err)
	}
	return s.createExternal(ctx, tx, p)
}

func (s *OAuth) refreshExternal(ctx context.Context, tx ports.Tx, identity domain.Identity, p ports.ProviderProfile) (domain.User, error) {
	now := s.Now().UTC()
	identity.Data, identity.LastSignInAt = profileData(p), &now
	if err := tx.Identities().Save(ctx, identity); err != nil {
		return domain.User{}, fmt.Errorf("update identity: %w", err)
	}
	user, err := s.sessions.loadUser(ctx, tx, identity.UserID)
	if err != nil {
		return user, err
	}
	user.UserMeta = user.UserMeta.Merge(identity.Data)
	return user, s.saveProviders(ctx, tx, user)
}

func (s *OAuth) linkExternal(ctx context.Context, tx ports.Tx, existing domain.User, p ports.ProviderProfile) (domain.User, error) {
	if !p.EmailVerified {
		return domain.User{}, domain.Reject(domain.KindEmailExists, "Unverified email with google already belongs to an existing account. Sign in to that account to link google")
	}
	if err := s.addIdentity(ctx, tx, existing.ID, p); err != nil {
		return domain.User{}, err
	}
	user, err := s.sessions.loadUser(ctx, tx, existing.ID)
	if err != nil {
		return user, err
	}
	user.UserMeta = user.UserMeta.Merge(profileData(p))
	if user, err = s.confirmIfNeeded(ctx, tx, user); err != nil {
		return user, err
	}
	return user, s.saveProviders(ctx, tx, user)
}

func (s *OAuth) confirmIfNeeded(ctx context.Context, tx ports.Tx, user domain.User) (domain.User, error) {
	if user.Confirmed() {
		return user, nil
	}
	return s.account.confirm(ctx, tx, user)
}

func (s *OAuth) createExternal(ctx context.Context, tx ports.Tx, p ports.ProviderProfile) (domain.User, error) {
	if !s.Settings.SignupEnabled {
		return domain.User{}, domain.Reject(domain.KindSignupDisabled, "Signups not allowed for this instance")
	}
	if !p.EmailVerified {
		return domain.User{}, domain.Reject(domain.KindProviderEmailUnknown, "Unverified email with google. Verify the email with google in order to sign in")
	}
	now := s.Now().UTC()
	user := domain.User{
		ID: domain.UserID(s.IDs.NewString()), Aud: s.Settings.Audience, Role: s.Settings.DefaultRole, Email: p.Email,
		EmailConfirmedAt: &now, AppMeta: domain.Metadata{}, UserMeta: profileData(p), CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Users().Create(ctx, user); err != nil {
		return user, fmt.Errorf("create user: %w", err)
	}
	if err := s.addIdentity(ctx, tx, user.ID, p); err != nil {
		return user, err
	}
	return user, s.saveProviders(ctx, tx, user)
}

func (s *OAuth) addIdentity(ctx context.Context, tx ports.Tx, user domain.UserID, p ports.ProviderProfile) error {
	now := s.Now().UTC()
	identity := domain.Identity{
		ID: domain.IdentityID(s.IDs.NewString()), UserID: user, Provider: domain.ProviderGoogle, ProviderID: p.Subject,
		Data: profileData(p), Email: p.Email, LastSignInAt: &now, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Identities().Create(ctx, identity); err != nil {
		return fmt.Errorf("create identity: %w", err)
	}
	return nil
}

func (s *OAuth) saveProviders(ctx context.Context, tx ports.Tx, user domain.User) error {
	identities, err := tx.Identities().ByUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("load identities: %w", err)
	}
	names := make([]string, 0, len(identities))
	for _, identity := range identities {
		names = append(names, string(identity.Provider))
	}
	encoded, err := json.Marshal(names)
	if err != nil {
		return fmt.Errorf("encode providers: %w", err)
	}
	user.AppMeta = user.AppMeta.With("providers", encoded)
	if len(names) > 0 {
		user.AppMeta = user.AppMeta.With("provider", quoted(names[0]))
	}
	if err := tx.Users().Save(ctx, user); err != nil {
		return fmt.Errorf("save user: %w", err)
	}
	return nil
}

func (s *OAuth) ExchangeCode(ctx context.Context, code, verifier string, c Client) (TokenGrant, error) {
	if code == "" || verifier == "" {
		return TokenGrant{}, rejectValidation("invalid request: both auth code and code verifier should be non-empty")
	}
	var grant TokenGrant
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		flow, err := s.redeemable(ctx, tx, code, verifier)
		if err != nil {
			return err
		}
		user, err := s.sessions.loadUser(ctx, tx, flow.UserID)
		if err != nil {
			return err
		}
		if grant, err = s.sessions.issue(ctx, tx, user, domain.Method(flow.Kind), c); err != nil {
			return err
		}
		grant.ProviderToken, grant.ProviderRefresh = flow.ProviderToken, flow.ProviderRefresh
		return tx.Flows().Delete(ctx, flow.ID)
	})
	if err != nil {
		return TokenGrant{}, wrapStore(err)
	}
	return grant, nil
}

func (s *OAuth) redeemable(ctx context.Context, tx ports.Tx, code, verifier string) (domain.FlowState, error) {
	flow, err := tx.Flows().ByAuthCode(ctx, domain.AuthCode(code))
	if errors.Is(err, domain.ErrNotFound) || flow.UserID == "" {
		return flow, domain.Reject(domain.KindFlowNotFound, "invalid flow state, no valid flow state found")
	}
	if err != nil {
		return flow, fmt.Errorf("find flow state: %w", err)
	}
	if s.flowExpired(flow) {
		return flow, domain.Reject(domain.KindFlowExpired, "invalid flow state, flow state has expired")
	}
	if !(Challenge{Value: flow.CodeChallenge, S256: true}).Verify(verifier) {
		return flow, domain.Reject(domain.KindBadCodeVerifier, "code challenge does not match previously saved code verifier")
	}
	return flow, nil
}

func (s *OAuth) flowExpired(flow domain.FlowState) bool {
	started := flow.CreatedAt
	if flow.AuthCodeIssuedAt != nil {
		started = *flow.AuthCodeIssuedAt
	}
	return s.Now().After(started.Add(s.Settings.FlowLifetime))
}
