package shell

import (
	"altune/api/auth/internal/core"
	"altune/api/auth/internal/ports"
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Caller struct {
	User    core.User
	Session core.Session
}

type Account struct {
	Deps
	passwords *Passwords
	sessions  *Sessions
}

func (s *Account) Authenticate(ctx context.Context, bearer string) (Caller, error) {
	if bearer == "" {
		return Caller{}, core.Reject(core.KindNoAuthorization, "This endpoint requires a valid Bearer token")
	}
	claims, err := s.Signer.Verify(bearer, s.Now())
	if err != nil {
		return Caller{}, core.Reject(core.KindBadJWT, "invalid JWT: unable to parse or verify signature, "+err.Error())
	}
	if claims.Audience != s.Settings.Audience {
		return Caller{}, rejectValidation("Token audience doesn't match request audience")
	}
	var caller Caller
	err = s.Store.Do(ctx, func(tx ports.Tx) error {
		user, err := s.sessions.loadUser(ctx, tx, claims.Subject)
		if err != nil {
			return forbidUnknownUser(err)
		}
		if user.Banned(s.Now()) {
			return core.Reject(core.KindBanned, "User is banned")
		}
		session, err := tx.Sessions().ByID(ctx, claims.SessionID)
		if errors.Is(err, core.ErrNotFound) || claims.SessionID == "" {
			return core.Reject(core.KindSessionNotFound, "Session from session_id claim in JWT does not exist")
		}
		if err != nil {
			return fmt.Errorf("load session: %w", err)
		}
		caller = Caller{User: user, Session: session}
		return nil
	})
	if err != nil {
		return Caller{}, wrapStore(err)
	}
	return caller, nil
}

func forbidUnknownUser(err error) error {
	if kind, ok := core.KindOf(err); ok && kind == core.KindUserNotFound {
		return core.Reject(core.KindUserNotFound, "User from sub claim in JWT does not exist")
	}
	return err
}

type LogoutScope string

const (
	ScopeGlobal LogoutScope = "global"
	ScopeLocal  LogoutScope = "local"
	ScopeOthers LogoutScope = "others"
)

func ParseScope(raw string) (LogoutScope, error) {
	switch raw {
	case "", "global":
		return ScopeGlobal, nil
	case "local":
		return ScopeLocal, nil
	case "others":
		return ScopeOthers, nil
	}
	return "", rejectValidation(fmt.Sprintf("Unsupported logout scope %q", raw))
}

func (s *Account) Logout(ctx context.Context, caller Caller, scope LogoutScope) error {
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		switch scope {
		case ScopeLocal:
			return tx.Sessions().Delete(ctx, caller.Session.ID)
		case ScopeOthers:
			return tx.Sessions().DeleteOthers(ctx, caller.User.ID, caller.Session.ID)
		case ScopeGlobal:
			return tx.Sessions().DeleteForUser(ctx, caller.User.ID)
		}
		return rejectValidation("Unsupported logout scope")
	})
	if err != nil {
		return fmt.Errorf("auth: logout: %w", err)
	}
	return nil
}

type UpdateInput struct {
	Email    string
	Password *string
	Data     core.Metadata
}

func (s *Account) UpdateUser(ctx context.Context, caller Caller, in UpdateInput) (core.User, error) {
	if in.Email != "" && !strings.EqualFold(in.Email, string(caller.User.Email)) {
		return core.User{}, rejectValidation("Changing the email address is not supported")
	}
	if err := s.checkOptionalStrength(in.Password); err != nil {
		return core.User{}, err
	}
	var updated core.User
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		user, err := s.sessions.loadUser(ctx, tx, caller.User.ID)
		if err != nil {
			return err
		}
		if user, err = s.changePassword(ctx, tx, user, caller.Session, in.Password); err != nil {
			return err
		}
		updated, err = s.changeMetadata(ctx, tx, user, in.Data)
		return err
	})
	if err != nil {
		return core.User{}, wrapStore(err)
	}
	return updated, nil
}

func (s *Account) checkOptionalStrength(password *string) error {
	if password == nil {
		return nil
	}
	return s.passwords.checkStrength(*password)
}

func (s *Account) changePassword(ctx context.Context, tx ports.Tx, user core.User, session core.Session, password *string) (core.User, error) {
	if password == nil {
		return user, nil
	}
	return s.replacePassword(ctx, tx, user, session, *password)
}

func (s *Account) changeMetadata(ctx context.Context, tx ports.Tx, user core.User, incoming core.Metadata) (core.User, error) {
	if incoming == nil {
		return user, nil
	}
	user.UserMeta = user.UserMeta.Merge(incoming)
	if err := tx.Users().Save(ctx, user); err != nil {
		return user, fmt.Errorf("save metadata: %w", err)
	}
	return user, nil
}

func (s *Account) replacePassword(ctx context.Context, tx ports.Tx, user core.User, session core.Session, password string) (core.User, error) {
	if err := s.requireAAL2(ctx, tx, user, session); err != nil {
		return user, err
	}
	if user.HasPassword() && bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) == nil {
		return user, core.Reject(core.KindSamePassword, "New password should be different from the old password.")
	}
	hash, err := s.passwords.hashPassword(password)
	if err != nil {
		return user, err
	}
	user.PasswordHash = hash
	user.ConfirmationToken, user.ConfirmationSentAt = "", nil
	user.RecoveryToken, user.RecoverySentAt = "", nil
	if err := tx.Users().Save(ctx, user); err != nil {
		return user, fmt.Errorf("save password: %w", err)
	}
	if err := tx.OneTimeTokens().ClearForUser(ctx, user.ID); err != nil {
		return user, fmt.Errorf("clear one-time tokens: %w", err)
	}
	if err := tx.Sessions().DeleteOthers(ctx, user.ID, session.ID); err != nil {
		return user, fmt.Errorf("end other sessions: %w", err)
	}
	return user, nil
}

func (s *Account) requireAAL2(ctx context.Context, tx ports.Tx, user core.User, session core.Session) error {
	if session.AAL == core.AAL2 {
		return nil
	}
	enrolled, err := tx.Users().HasVerifiedFactor(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("check second factor: %w", err)
	}
	if enrolled {
		return core.Reject(core.KindInsufficientAAL, "AAL2 session is required to update email or password when MFA is enabled.")
	}
	return nil
}

func (s *Account) confirm(ctx context.Context, tx ports.Tx, user core.User) (core.User, error) {
	now := s.Now().UTC()
	user.EmailConfirmedAt = &now
	user.ConfirmationToken = ""
	user.UserMeta = user.UserMeta.With("email_verified", []byte("true"))
	if err := tx.Users().Save(ctx, user); err != nil {
		return user, fmt.Errorf("confirm user: %w", err)
	}
	if err := tx.OneTimeTokens().ClearForUser(ctx, user.ID); err != nil {
		return user, fmt.Errorf("clear one-time tokens: %w", err)
	}
	identities, err := tx.Identities().ByUser(ctx, user.ID)
	if err != nil {
		return user, fmt.Errorf("load identities: %w", err)
	}
	for i, identity := range identities {
		if identity.Provider != core.ProviderEmail {
			continue
		}
		identity.Data = identity.Data.With("email_verified", []byte("true"))
		if err := tx.Identities().Save(ctx, identity); err != nil {
			return user, fmt.Errorf("verify identity: %w", err)
		}
		identities[i] = identity
	}
	user.Identities = identities
	return user, nil
}
