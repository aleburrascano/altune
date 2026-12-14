package persistence

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/database"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.ModelRegistry = (*PostgresModelRegistry)(nil)

type PostgresModelRegistry struct {
	pool *pgxpool.Pool
}

func NewPostgresModelRegistry(pool *pgxpool.Pool) *PostgresModelRegistry {
	return &PostgresModelRegistry{pool: pool}
}

const liveModelSQL = `
	SELECT m.id, m.document::text
	FROM search_model_live l
	JOIN search_models m ON m.id = l.model_id
	WHERE l.kind = $1`

const insertModelSQL = `
	INSERT INTO search_models (kind, document, training_data_hash, created_by, reason)
	VALUES ($1, $2::jsonb, $3, $4, $5)
	RETURNING id`

const listModelsSQL = `
	SELECT m.id, m.created_at, m.created_by, m.reason, m.training_data_hash, COALESCE(l.model_id = m.id, false)
	FROM search_models m
	LEFT JOIN search_model_live l ON l.kind = m.kind
	WHERE m.kind = $1
	ORDER BY m.id DESC
	LIMIT $2`

const pointModelSQL = `
	INSERT INTO search_model_live (kind, model_id, reason)
	SELECT kind, id, $3 FROM search_models WHERE id = $2 AND kind = $1
	ON CONFLICT (kind) DO UPDATE
	SET model_id = EXCLUDED.model_id, moved_at = now(), reason = EXCLUDED.reason`

func (r *PostgresModelRegistry) Live(ctx context.Context, kind domain.ModelKind) (domain.ModelVersion, bool, error) {
	if !kind.Valid() {
		return domain.ModelVersion{}, false, fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	var version domain.ModelVersion
	var document string
	err := r.pool.QueryRow(ctx, liveModelSQL, string(kind)).Scan(&version.ID, &document)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ModelVersion{}, false, nil
	}
	if err != nil {
		return domain.ModelVersion{}, false, fmt.Errorf("read the live %s model: %w", kind, err)
	}
	version.Document = []byte(document)
	return version, true, nil
}

func (r *PostgresModelRegistry) Publish(ctx context.Context, kind domain.ModelKind, document []byte, hash, createdBy, reason string) (domain.ModelID, error) {
	if err := domain.ValidateModelPublication(kind, document, hash, createdBy, reason); err != nil {
		return 0, err
	}
	var id domain.ModelID
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, insertModelSQL, string(kind), string(document), hash, createdBy, reason).Scan(&id); err != nil {
			return fmt.Errorf("insert the %s model: %w", kind, err)
		}
		if _, err := tx.Exec(ctx, pointModelSQL, string(kind), id, reason); err != nil {
			return fmt.Errorf("point %s at the new model: %w", kind, err)
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("publish a %s model: %w", kind, err)
	}
	return id, nil
}

func (r *PostgresModelRegistry) List(ctx context.Context, kind domain.ModelKind, limit int) ([]domain.ModelListing, error) {
	if !kind.Valid() {
		return nil, fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if err := domain.ValidateListingLimit(limit); err != nil {
		return nil, fmt.Errorf("list %s models: %w", kind, err)
	}
	rows, err := r.pool.Query(ctx, listModelsSQL, string(kind), limit)
	if err != nil {
		return nil, fmt.Errorf("list %s models: %w", kind, err)
	}
	listing, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.ModelListing, error) {
		var m domain.ModelListing
		if err := row.Scan(&m.ID, &m.CreatedAt, &m.CreatedBy, &m.Reason, &m.TrainingDataHash, &m.Live); err != nil {
			return m, fmt.Errorf("scan a %s model: %w", kind, err)
		}
		return m, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect the %s models: %w", kind, err)
	}
	return listing, nil
}

func (r *PostgresModelRegistry) Point(ctx context.Context, kind domain.ModelKind, id domain.ModelID, reason string) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if reason == "" {
		return domain.ErrModelInvalid
	}
	tag, err := r.pool.Exec(ctx, pointModelSQL, string(kind), id, reason)
	if err != nil {
		return fmt.Errorf("point %s at model %d: %w", kind, id, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s %d", domain.ErrModelNotFound, kind, id)
	}
	return nil
}
