package authtest

import (
	"altune/api/auth/internal/adapters/handler"
	"altune/api/auth/internal/adapters/memory"
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"context"
	"fmt"
	"net/http"
	"sync"
)

func SpecRoutes() http.Handler {
	return handler.SpecRoutes()
}

type (
	Mail        = ports.Mail
	Mailer      = ports.Mailer
	MemoryStore = memory.Store
	Store       = ports.Store
	User        = domain.User
	Identity    = domain.Identity
	Email       = domain.Email
	Snapshot    = memory.Snapshot
)

var NewMemoryStore = memory.NewStore

func SeedUser(ctx context.Context, store *MemoryStore, user User, identity Identity) error {
	err := store.Do(ctx, func(tx ports.Tx) error {
		if err := tx.Users().Create(ctx, user); err != nil {
			return fmt.Errorf("seed user: %w", err)
		}
		if err := tx.Identities().Create(ctx, identity); err != nil {
			return fmt.Errorf("seed identity: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	return nil
}

type Outbox struct {
	mu   sync.Mutex
	sent []Mail
}

func (o *Outbox) Send(_ context.Context, mail Mail) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.sent = append(o.sent, mail)
	return nil
}

func (o *Outbox) Sent() []Mail {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]Mail(nil), o.sent...)
}
