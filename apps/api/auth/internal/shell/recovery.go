package shell

import (
	"altune/api/auth/internal/core"
	"altune/api/auth/internal/ports"
	"context"
	"errors"
	"fmt"
)

type Recovery struct {
	Deps
	links *Links
}

func (s *Recovery) Recover(ctx context.Context, rawEmail string, challenge Challenge, redirectTo string) error {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	err = s.Store.Do(ctx, func(tx ports.Tx) error {
		user, err := tx.Users().ByEmail(ctx, s.Settings.Audience, email)
		if errors.Is(err, core.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find user: %w", err)
		}
		if err := s.links.throttled(user.RecoverySentAt); err != nil {
			return err
		}
		if err := s.startFlow(ctx, tx, user.ID, core.FlowRecovery, "recovery", challenge); err != nil {
			return err
		}
		_, err = s.links.sendLink(ctx, tx, linkRequest{user: user, kind: core.OneTimeRecovery, pkce: challenge.Present(), redirect: redirectTo})
		return err
	})
	if err != nil {
		return wrapStore(err)
	}
	return nil
}

func (s *Recovery) startFlow(ctx context.Context, tx ports.Tx, user core.UserID, kind core.FlowKind, provider string, challenge Challenge) error {
	if !challenge.Present() {
		return nil
	}
	flow := core.FlowState{
		ID: core.FlowID(s.IDs.NewString()), UserID: user, AuthCode: core.AuthCode(s.IDs.NewString()),
		CodeChallenge: challenge.Value, Provider: provider, Kind: kind, CreatedAt: s.Now().UTC(),
	}
	if err := tx.Flows().Create(ctx, flow); err != nil {
		return fmt.Errorf("create flow state: %w", err)
	}
	return nil
}
