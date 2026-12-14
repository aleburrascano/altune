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
	SELECT m.id, m.document::text, l.pinned
	FROM search_model_live l
	JOIN search_models m ON m.id = l.model_id
	WHERE l.kind = $1`

const insertModelSQL = `
	INSERT INTO search_models (kind, document, training_data_hash, created_by, reason)
	VALUES ($1, $2::jsonb, $3, $4, $5)
	RETURNING id`

const listModelsSQL = `
	SELECT m.id, m.created_at, m.created_by, m.reason, m.training_data_hash,
		COALESCE(l.model_id = m.id, false), COALESCE(l.model_id = m.id AND l.pinned, false)
	FROM search_models m
	LEFT JOIN search_model_live l ON l.kind = m.kind
	WHERE m.kind = $1
	ORDER BY m.id DESC
	LIMIT $2`

const recentModelsSQL = `
	SELECT id, document::text
	FROM search_models
	WHERE kind = $1
	ORDER BY id DESC
	LIMIT $2`

const publishPointSQL = `
	INSERT INTO search_model_live (kind, model_id, reason)
	SELECT kind, id, $3 FROM search_models WHERE id = $2 AND kind = $1
	ON CONFLICT (kind) DO UPDATE
	SET model_id = EXCLUDED.model_id, moved_at = now(), reason = EXCLUDED.reason
	WHERE NOT search_model_live.pinned`

const pointModelSQL = `
	INSERT INTO search_model_live (kind, model_id, reason, pinned)
	SELECT kind, id, $3, true FROM search_models WHERE id = $2 AND kind = $1
	ON CONFLICT (kind) DO UPDATE
	SET model_id = EXCLUDED.model_id, moved_at = now(), reason = EXCLUDED.reason, pinned = true`

const unpinModelSQL = `
	UPDATE search_model_live SET pinned = false, moved_at = now(), reason = $2 WHERE kind = $1`

func (r *PostgresModelRegistry) Live(ctx context.Context, kind domain.ModelKind) (domain.ModelVersion, bool, error) {
	if !kind.Valid() {
		return domain.ModelVersion{}, false, fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	var version domain.ModelVersion
	var document string
	err := r.pool.QueryRow(ctx, liveModelSQL, string(kind)).Scan(&version.ID, &document, &version.Pinned)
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
		tag, err := tx.Exec(ctx, publishPointSQL, string(kind), id, reason)
		if err != nil {
			return fmt.Errorf("point %s at the new model: %w", kind, err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: %s", domain.ErrModelPinned, kind)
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
		if err := row.Scan(&m.ID, &m.CreatedAt, &m.CreatedBy, &m.Reason, &m.TrainingDataHash, &m.Live, &m.Pinned); err != nil {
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

func (r *PostgresModelRegistry) Unpin(ctx context.Context, kind domain.ModelKind, reason string) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if reason == "" {
		return domain.ErrModelInvalid
	}
	if _, err := r.pool.Exec(ctx, unpinModelSQL, string(kind), reason); err != nil {
		return fmt.Errorf("unpin %s: %w", kind, err)
	}
	return nil
}

func (r *PostgresModelRegistry) Recent(ctx context.Context, kind domain.ModelKind, limit int) ([]domain.ModelVersion, error) {
	if !kind.Valid() {
		return nil, fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if err := domain.ValidateListingLimit(limit); err != nil {
		return nil, fmt.Errorf("read recent %s models: %w", kind, err)
	}
	rows, err := r.pool.Query(ctx, recentModelsSQL, string(kind), limit)
	if err != nil {
		return nil, fmt.Errorf("read recent %s models: %w", kind, err)
	}
	versions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.ModelVersion, error) {
		var (
			v        domain.ModelVersion
			document string
		)
		if err := row.Scan(&v.ID, &document); err != nil {
			return v, fmt.Errorf("scan a %s model: %w", kind, err)
		}
		v.Document = []byte(document)
		return v, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect the recent %s models: %w", kind, err)
	}
	return versions, nil
}
