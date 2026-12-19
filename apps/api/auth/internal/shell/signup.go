package shell

import (
	"altune/api/auth/internal/core"
	"altune/api/auth/internal/ports"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

type SignUpInput struct {
	Email      string
	Password   string
	Data       core.Metadata
	Challenge  Challenge
	RedirectTo string
}

type SignUpResult struct {
	Grant *TokenGrant
	User  core.User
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
		return SignUpResult{}, core.Reject(core.KindSignupDisabled, "Signups not allowed for this instance")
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

func (s *SignUps) register(ctx context.Context, tx ports.Tx, in SignUpInput, email core.Email, hash string, c Client) (SignUpResult, error) {
	existing, err := tx.Users().ByEmailIdentity(ctx, s.Settings.Audience, email)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return SignUpResult{}, fmt.Errorf("find existing user: %w", err)
	}
	if err == nil {
		return s.registerExisting(ctx, tx, in, existing)
	}
	user, err := s.createUser(ctx, tx, in.Data, email, hash)
	if err != nil {
		return SignUpResult{}, err
	}
	if s.Settings.Autoconfirm {
		return s.confirmedSignUp(ctx, tx, user, c)
	}
	return s.pendingSignUp(ctx, tx, user, in)
}

func (s *SignUps) createUser(ctx context.Context, tx ports.Tx, profile core.Metadata, email core.Email, hash string) (core.User, error) {
	now := s.Now().UTC()
	user := core.User{
		ID: core.UserID(s.IDs.NewString()), Aud: s.Settings.Audience, Role: s.Settings.DefaultRole, Email: email, PasswordHash: hash,
		AppMeta:  core.Metadata{"provider": []byte(`"email"`), "providers": []byte(`["email"]`)},
		UserMeta: profile, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Users().Create(ctx, user); err != nil {
		return core.User{}, fmt.Errorf("create user: %w", err)
	}
	identity := core.Identity{
		ID: core.IdentityID(s.IDs.NewString()), UserID: user.ID, Provider: core.ProviderEmail, ProviderID: core.ProviderSubject(user.ID),
		Data: identityData(user, profile), Email: email, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Identities().Create(ctx, identity); err != nil {
		return core.User{}, fmt.Errorf("create identity: %w", err)
	}
	user.Identities = []core.Identity{identity}
	return user, nil
}

func (s *SignUps) requireUnregistered(ctx context.Context, tx ports.Tx, email core.Email) error {
	_, err := tx.Users().ByEmailIdentity(ctx, s.Settings.Audience, email)
	if errors.Is(err, core.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find existing user: %w", err)
	}
	return core.Reject(core.KindUserAlreadyExists, "User already registered")
}

func (s *SignUps) Provision(ctx context.Context, rawEmail, password string) (core.UserID, error) {
	if password == "" {
		return "", rejectValidation("A password is required")
	}
	if err := s.passwords.checkStrength(password); err != nil {
		return "", err
	}
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return "", err
	}
	hash, err := s.passwords.hashPassword(password)
	if err != nil {
		return "", err
	}
	var id core.UserID
	err = s.Store.Do(ctx, func(tx ports.Tx) error {
		if err := s.requireUnregistered(ctx, tx, email); err != nil {
			return err
		}
		user, err := s.createUser(ctx, tx, nil, email, hash)
		if err != nil {
			return err
		}
		user, err = s.account.confirm(ctx, tx, user)
		if err != nil {
			return err
		}
		id = user.ID
		return nil
	})
	if err != nil {
		return "", wrapStore(err)
	}
	return id, nil
}

func identityData(user core.User, extra core.Metadata) core.Metadata {
	claims := core.Metadata{}.Merge(extra)
	claims = claims.With("sub", quoted(string(user.ID)))
	claims = claims.With("email", quoted(string(user.Email)))
	claims = claims.With("email_verified", []byte("false"))
	return claims.With("phone_verified", []byte("false"))
}

func (s *SignUps) registerExisting(ctx context.Context, tx ports.Tx, in SignUpInput, existing core.User) (SignUpResult, error) {
	switch {
	case !existing.Confirmed():
		return s.pendingSignUp(ctx, tx, existing, in)
	case s.Settings.Autoconfirm:
		return SignUpResult{}, core.Reject(core.KindUserAlreadyExists, "User already registered")
	default:
		return SignUpResult{User: s.decoy(existing.Email, in.Data)}, nil
	}
}

func (s *SignUps) pendingSignUp(ctx context.Context, tx ports.Tx, user core.User, in SignUpInput) (SignUpResult, error) {
	if err := s.links.throttled(user.ConfirmationSentAt); err != nil {
		return SignUpResult{}, err
	}
	if err := s.recovery.startFlow(ctx, tx, user.ID, core.FlowSignup, string(core.ProviderEmail), in.Challenge); err != nil {
		return SignUpResult{}, err
	}
	sent, err := s.links.sendLink(ctx, tx, linkRequest{user: user, kind: core.OneTimeConfirmation, pkce: in.Challenge.Present(), redirect: in.RedirectTo})
	if err != nil {
		return SignUpResult{}, err
	}
	return SignUpResult{User: sent}, nil
}

func (s *SignUps) confirmedSignUp(ctx context.Context, tx ports.Tx, user core.User, c Client) (SignUpResult, error) {
	user, err := s.account.confirm(ctx, tx, user)
	if err != nil {
		return SignUpResult{}, err
	}
	grant, err := s.sessions.issue(ctx, tx, user, core.MethodPassword, c)
	if err != nil {
		return SignUpResult{}, err
	}
	return SignUpResult{Grant: &grant, User: grant.User}, nil
}

func (s *SignUps) decoy(email core.Email, meta core.Metadata) core.User {
	now := s.Now().UTC()
	return core.User{
		ID: core.UserID(s.IDs.NewString()), Aud: s.Settings.Audience, Email: email, ConfirmationSentAt: &now,
		CreatedAt: now, UpdatedAt: now, UserMeta: meta,
		AppMeta: core.Metadata{"provider": []byte(`"email"`), "providers": []byte(`["email"]`)},
	}
}

func quoted(v string) []byte {
	encoded, err := json.Marshal(v)
	if err != nil {
		return []byte(`""`)
	}
	return encoded
}
