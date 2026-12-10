package service

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

type SignUpInput struct {
	Email      string
	Password   string
	Data       domain.Metadata
	Challenge  Challenge
	RedirectTo string
}

type SignUpResult struct {
	Grant *TokenGrant
	User  domain.User
}

type SignUps struct {
	Deps
	passwords *Passwords
	sessions  *Sessions
	links     *Links
	recovery  *Recovery
	account   *Account
}

func (s *SignUps) SignUp(ctx context.Context, in SignUpInput, c Client) (SignUpResult, error) {
	if !s.Settings.SignupEnabled {
		return SignUpResult{}, domain.Reject(domain.KindSignupDisabled, "Signups not allowed for this instance")
	}
	if in.Password == "" {
		return SignUpResult{}, rejectValidation("Signup requires a valid password")
	}
	if err := s.passwords.checkStrength(in.Password); err != nil {
		return SignUpResult{}, err
	}
	email, err := normalizeEmail(in.Email)
	if err != nil {
		return SignUpResult{}, err
	}
	hash, err := s.passwords.hashPassword(in.Password)
	if err != nil {
		return SignUpResult{}, err
	}
	var result SignUpResult
	err = s.Store.Do(ctx, func(tx ports.Tx) error {
		var err error
		result, err = s.register(ctx, tx, in, email, hash, c)
		return err
	})
	if err != nil {
		return SignUpResult{}, wrapStore(err)
	}
	return result, nil
}

func (s *SignUps) register(ctx context.Context, tx ports.Tx, in SignUpInput, email domain.Email, hash string, c Client) (SignUpResult, error) {
	existing, err := tx.Users().ByEmailIdentity(ctx, s.Settings.Audience, email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return SignUpResult{}, fmt.Errorf("find existing user: %w", err)
	}
	if err == nil {
		return s.registerExisting(ctx, tx, in, existing)
	}
	now := s.Now().UTC()
	user := domain.User{
		ID: domain.UserID(s.IDs.NewString()), Aud: s.Settings.Audience, Role: s.Settings.DefaultRole, Email: email, PasswordHash: hash,
		AppMeta:  domain.Metadata{"provider": []byte(`"email"`), "providers": []byte(`["email"]`)},
		UserMeta: in.Data, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Users().Create(ctx, user); err != nil {
		return SignUpResult{}, fmt.Errorf("create user: %w", err)
	}
	identity := domain.Identity{
		ID: domain.IdentityID(s.IDs.NewString()), UserID: user.ID, Provider: domain.ProviderEmail, ProviderID: domain.ProviderSubject(user.ID),
		Data: identityData(user, in.Data), Email: email, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Identities().Create(ctx, identity); err != nil {
		return SignUpResult{}, fmt.Errorf("create identity: %w", err)
	}
	user.Identities = []domain.Identity{identity}
	if s.Settings.Autoconfirm {
		return s.confirmedSignUp(ctx, tx, user, c)
	}
	return s.pendingSignUp(ctx, tx, user, in)
}

func identityData(user domain.User, extra domain.Metadata) domain.Metadata {
	claims := domain.Metadata{}.Merge(extra)
	claims = claims.With("sub", quoted(string(user.ID)))
	claims = claims.With("email", quoted(string(user.Email)))
	claims = claims.With("email_verified", []byte("false"))
	return claims.With("phone_verified", []byte("false"))
}

func (s *SignUps) registerExisting(ctx context.Context, tx ports.Tx, in SignUpInput, existing domain.User) (SignUpResult, error) {
	switch {
	case !existing.Confirmed():
		return s.pendingSignUp(ctx, tx, existing, in)
	case s.Settings.Autoconfirm:
		return SignUpResult{}, domain.Reject(domain.KindUserAlreadyExists, "User already registered")
	default:
		return SignUpResult{User: s.decoy(existing.Email, in.Data)}, nil
	}
}

func (s *SignUps) pendingSignUp(ctx context.Context, tx ports.Tx, user domain.User, in SignUpInput) (SignUpResult, error) {
	if err := s.links.throttled(user.ConfirmationSentAt); err != nil {
		return SignUpResult{}, err
	}
	if err := s.recovery.startFlow(ctx, tx, user.ID, domain.FlowSignup, string(domain.ProviderEmail), in.Challenge); err != nil {
		return SignUpResult{}, err
	}
	sent, err := s.links.sendLink(ctx, tx, linkRequest{user: user, kind: domain.OneTimeConfirmation, pkce: in.Challenge.Present(), redirect: in.RedirectTo})
	if err != nil {
		return SignUpResult{}, err
	}
	return SignUpResult{User: sent}, nil
}

func (s *SignUps) confirmedSignUp(ctx context.Context, tx ports.Tx, user domain.User, c Client) (SignUpResult, error) {
	user, err := s.account.confirm(ctx, tx, user)
	if err != nil {
		return SignUpResult{}, err
	}
	grant, err := s.sessions.issue(ctx, tx, user, domain.MethodPassword, c)
	if err != nil {
		return SignUpResult{}, err
	}
	return SignUpResult{Grant: &grant, User: grant.User}, nil
}

func (s *SignUps) decoy(email domain.Email, meta domain.Metadata) domain.User {
	now := s.Now().UTC()
	return domain.User{
		ID: domain.UserID(s.IDs.NewString()), Aud: s.Settings.Audience, Email: email, ConfirmationSentAt: &now,
		CreatedAt: now, UpdatedAt: now, UserMeta: meta,
		AppMeta: domain.Metadata{"provider": []byte(`"email"`), "providers": []byte(`["email"]`)},
	}
}

func quoted(v string) []byte {
	encoded, err := json.Marshal(v)
	if err != nil {
		return []byte(`""`)
	}
	return encoded
}
