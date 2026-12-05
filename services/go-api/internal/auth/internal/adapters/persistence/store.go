package persistence

import (
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/ports"
	"altune/go-api/internal/shared/database"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const uniqueViolation = "23505"

type Store struct{ pool *pgxpool.Pool }

var errPoolRequired = errors.New("auth: the store needs a database pool")

func NewStore(pool *pgxpool.Pool) (*Store, error) {
	if pool == nil {
		return nil, errPoolRequired
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Do(ctx context.Context, fn func(ports.Tx) error) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error { return fn(&txn{tx: tx}) })
	if err != nil {
		return fmt.Errorf("auth store: %w", err)
	}
	return nil
}

type txn struct{ tx pgx.Tx }

func (t *txn) Users() ports.UserRepo { return userRepo{t.tx} }

func (t *txn) Identities() ports.IdentityRepo { return identityRepo{t.tx} }

func (t *txn) Sessions() ports.SessionRepo { return sessionRepo{t.tx} }

func (t *txn) RefreshTokens() ports.RefreshTokenRepo { return refreshTokenRepo{t.tx} }

func (t *txn) Flows() ports.FlowRepo { return flowRepo{t.tx} }

func (t *txn) OneTimeTokens() ports.OneTimeTokenRepo { return oneTimeRepo{t.tx} }

func mapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return domain.ErrConflict
	}
	return fmt.Errorf("%s: %w", op, err)
}

func decodeMetadata(raw []byte) (domain.Metadata, error) {
	meta := domain.Metadata{}
	if len(raw) == 0 {
		return meta, nil
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, fmt.Errorf("decode metadata: %w", err)
	}
	return meta, nil
}

func encodeMetadata(meta domain.Metadata) ([]byte, error) {
	if meta == nil {
		return []byte("{}"), nil
	}
	encoded, err := json.Marshal(meta)
	if err != nil {
		return nil, fmt.Errorf("encode metadata: %w", err)
	}
	return encoded, nil
}
