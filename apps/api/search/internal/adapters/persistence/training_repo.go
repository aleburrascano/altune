package persistence

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/database"
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.TrainingStore = (*PostgresTrainingStore)(nil)

type PostgresTrainingStore struct {
	pool *pgxpool.Pool
}

func NewPostgresTrainingStore(pool *pgxpool.Pool) *PostgresTrainingStore {
	return &PostgresTrainingStore{pool: pool}
}

const insertTrainingRecordSQL = `
	INSERT INTO search_training_records (search_id, label, signature, kind, position, tapped_at, query_group, providers, relevance, facts)
	SELECT $1::uuid, $2::text, $3::text, $4::text, $5::bigint, $6::timestamptz, $7::text, $8::jsonb, $9::jsonb, $10::jsonb
	WHERE EXISTS (
		SELECT 1 FROM search_events e
		WHERE e.search_id = $1::uuid AND e.query_norm IS NOT NULL
		LIMIT 1
		FOR SHARE
	)
	ON CONFLICT (search_id, signature, label) DO NOTHING`

const trainingKeysSQL = `SELECT search_id, signature, label FROM search_training_records`

const trainingRecordsSQL = `
	SELECT search_id, label, signature, kind, position, tapped_at, query_group, providers::text, relevance::text, facts::text
	FROM search_training_records
	ORDER BY tapped_at, search_id, signature, label`

const insertTrainingPageSQL = `
	INSERT INTO search_training_pages (seed, tapped_at, partial, listings, facts)
	VALUES ($1, $2, $3, $4::jsonb, $5::jsonb)
	ON CONFLICT (seed) DO NOTHING`

const trainingSeedsSQL = `SELECT seed FROM search_training_pages`

const trainingPagesSQL = `
	SELECT seed, tapped_at, partial, listings::text, facts::text
	FROM search_training_pages
	ORDER BY seed`

type answersDoc struct {
	Groups [][]domain.SearchResult `json:"groups"`
}

type relevanceDoc map[string]float64

type factsDoc struct {
	ISRCs []string `json:"isrcs,omitempty"`
	UPCs  []string `json:"upcs,omitempty"`
}

type listingDoc struct {
	Provider string                `json:"provider"`
	Releases []domain.SearchResult `json:"releases"`
}

func encodeDoc[T any](v T) ([]byte, error) {
	encoded, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode a training document: %w", err)
	}
	return encoded, nil
}

func decodeDoc[T any](text string) (T, error) {
	var v T
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return v, fmt.Errorf("decode a training document: %w", err)
	}
	return v, nil
}

func factsDocsOf(facts map[string]domain.ItemFacts) map[string]factsDoc {
	out := make(map[string]factsDoc, len(facts))
	for key, f := range facts {
		out[key] = factsDoc{ISRCs: f.ISRCs, UPCs: f.UPCs}
	}
	return out
}

func factsOfDocs(docs map[string]factsDoc) map[string]domain.ItemFacts {
	if len(docs) == 0 {
		return nil
	}
	out := make(map[string]domain.ItemFacts, len(docs))
	for key, d := range docs {
		out[key] = domain.ItemFacts{ISRCs: d.ISRCs, UPCs: d.UPCs}
	}
	return out
}

func (s *PostgresTrainingStore) AddRecords(ctx context.Context, records []domain.TrainingRecord) error {
	if len(records) == 0 {
		return nil
	}
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		for _, rec := range records {
			if err := insertRecord(ctx, tx, rec); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("store training records: %w", err)
	}
	return nil
}

func insertRecord(ctx context.Context, tx pgx.Tx, rec domain.TrainingRecord) error {
	searchID, err := uuid.Parse(string(rec.SearchID))
	if err != nil {
		return fmt.Errorf("training record search id: %w", err)
	}
	if !rec.Label.Valid() || rec.Signature == "" || rec.Group == "" {
		return fmt.Errorf("training record needs a label, a signature and a group: %w", domain.ErrModelInvalid)
	}
	providers, err := encodeDoc(answersDoc{Groups: rec.Providers})
	if err != nil {
		return err
	}
	relevance, err := encodeDoc(relevanceDoc(rec.Relevance))
	if err != nil {
		return err
	}
	facts, err := encodeDoc(factsDocsOf(rec.Facts))
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, insertTrainingRecordSQL, searchID, string(rec.Label), rec.Signature, rec.Kind, rec.Position, rec.At, rec.Group, providers, relevance, facts)
	if err != nil {
		return fmt.Errorf("insert a training record: %w", err)
	}
	return nil
}

func (s *PostgresTrainingStore) CapturedKeys(ctx context.Context) (map[domain.TrainingKey]bool, error) {
	rows, err := s.pool.Query(ctx, trainingKeysSQL)
	if err != nil {
		return nil, fmt.Errorf("read the captured training keys: %w", err)
	}
	keys, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.TrainingKey, error) {
		var (
			k        domain.TrainingKey
			searchID uuid.UUID
			label    string
		)
		if err := row.Scan(&searchID, &k.Signature, &label); err != nil {
			return k, fmt.Errorf("scan a training key: %w", err)
		}
		k.SearchID, k.Label = domain.SearchID(searchID.String()), domain.TrainingLabel(label)
		return k, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect the training keys: %w", err)
	}
	set := make(map[domain.TrainingKey]bool, len(keys))
	for _, k := range keys {
		set[k] = true
	}
	return set, nil
}

func (s *PostgresTrainingStore) Records(ctx context.Context) ([]domain.TrainingRecord, error) {
	rows, err := s.pool.Query(ctx, trainingRecordsSQL)
	if err != nil {
		return nil, fmt.Errorf("read the training records: %w", err)
	}
	records, err := pgx.CollectRows(rows, scanTrainingRecord)
	if err != nil {
		return nil, fmt.Errorf("collect the training records: %w", err)
	}
	return records, nil
}

func scanTrainingRecord(row pgx.CollectableRow) (domain.TrainingRecord, error) {
	var (
		rec                           domain.TrainingRecord
		searchID                      uuid.UUID
		label, providers, rel, factTx string
	)
	if err := row.Scan(&searchID, &label, &rec.Signature, &rec.Kind, &rec.Position, &rec.At, &rec.Group, &providers, &rel, &factTx); err != nil {
		return rec, fmt.Errorf("scan a training record: %w", err)
	}
	rec.SearchID, rec.Label, rec.At = domain.SearchID(searchID.String()), domain.TrainingLabel(label), rec.At.UTC()
	answers, err := decodeDoc[answersDoc](providers)
	if err != nil {
		return rec, err
	}
	relevance, err := decodeDoc[relevanceDoc](rel)
	if err != nil {
		return rec, err
	}
	facts, err := decodeDoc[map[string]factsDoc](factTx)
	if err != nil {
		return rec, err
	}
	rec.Providers, rec.Relevance, rec.Facts = answers.Groups, domain.Relevance(relevance), factsOfDocs(facts)
	return rec, nil
}

func (s *PostgresTrainingStore) AddPages(ctx context.Context, pages []domain.TrainingPage) error {
	if len(pages) == 0 {
		return nil
	}
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		for _, page := range pages {
			if err := insertPage(ctx, tx, page); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("store training pages: %w", err)
	}
	return nil
}

func insertPage(ctx context.Context, tx pgx.Tx, page domain.TrainingPage) error {
	if page.Seed == "" {
		return fmt.Errorf("training page needs a seed: %w", domain.ErrModelInvalid)
	}
	listings := make([]listingDoc, len(page.Listings))
	for i, l := range page.Listings {
		listings[i] = listingDoc{Provider: string(l.Provider), Releases: l.Releases}
	}
	encodedListings, err := encodeDoc(listings)
	if err != nil {
		return err
	}
	encodedFacts, err := encodeDoc(factsDocsOf(page.Facts))
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, insertTrainingPageSQL, page.Seed, page.At, page.Partial, encodedListings, encodedFacts); err != nil {
		return fmt.Errorf("insert a training page: %w", err)
	}
	return nil
}

func (s *PostgresTrainingStore) CapturedSeeds(ctx context.Context) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, trainingSeedsSQL)
	if err != nil {
		return nil, fmt.Errorf("read the captured page seeds: %w", err)
	}
	seeds, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("collect the page seeds: %w", err)
	}
	set := make(map[string]bool, len(seeds))
	for _, seed := range seeds {
		set[seed] = true
	}
	return set, nil
}

func (s *PostgresTrainingStore) Pages(ctx context.Context) ([]domain.TrainingPage, error) {
	rows, err := s.pool.Query(ctx, trainingPagesSQL)
	if err != nil {
		return nil, fmt.Errorf("read the training pages: %w", err)
	}
	pages, err := pgx.CollectRows(rows, scanTrainingPage)
	if err != nil {
		return nil, fmt.Errorf("collect the training pages: %w", err)
	}
	return pages, nil
}

func scanTrainingPage(row pgx.CollectableRow) (domain.TrainingPage, error) {
	var (
		page             domain.TrainingPage
		listingTx, facTx string
	)
	if err := row.Scan(&page.Seed, &page.At, &page.Partial, &listingTx, &facTx); err != nil {
		return page, fmt.Errorf("scan a training page: %w", err)
	}
	page.At = page.At.UTC()
	listings, err := decodeDoc[[]listingDoc](listingTx)
	if err != nil {
		return page, err
	}
	for _, l := range listings {
		page.Listings = append(page.Listings, domain.ReleaseListing{Provider: domain.Provider(l.Provider), Releases: l.Releases})
	}
	facts, err := decodeDoc[map[string]factsDoc](facTx)
	if err != nil {
		return page, err
	}
	page.Facts = factsOfDocs(facts)
	return page, nil
}
