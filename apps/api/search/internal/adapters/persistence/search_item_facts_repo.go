package persistence

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	_ ports.FactsReader = (*PostgresFactsRepository)(nil)
	_ ports.FactsWriter = (*PostgresFactsRepository)(nil)

	_ ports.RecordingsReader = (*PostgresFactsRepository)(nil)
)

type PostgresFactsRepository struct {
	pool *pgxpool.Pool
	now  clock.Func
}

func NewPostgresFactsRepository(pool *pgxpool.Pool, now clock.Func) *PostgresFactsRepository {
	if now == nil {
		panic("persistence.NewPostgresFactsRepository: a clock is required")
	}
	return &PostgresFactsRepository{pool: pool, now: now}
}

const factsForSQL = `
	SELECT f.provider, f.external_id, f.item_kind, f.scheme, f.value
	FROM search_item_facts f
	JOIN unnest($1::text[], $2::text[], $3::text[]) AS wanted(provider, external_id, item_kind)
	  ON f.provider = wanted.provider AND f.external_id = wanted.external_id AND f.item_kind = wanted.item_kind
	WHERE f.retracted_at IS NULL
	ORDER BY f.value`

func (r *PostgresFactsRepository) FactsFor(ctx context.Context, refs []domain.SourceRef) (map[domain.SourceRef]domain.ItemFacts, error) {
	found := make(map[domain.SourceRef]domain.ItemFacts)
	if len(refs) == 0 {
		return found, nil
	}
	providers, externalIDs, kinds := make([]string, len(refs)), make([]string, len(refs)), make([]string, len(refs))
	for i, ref := range refs {
		providers[i], externalIDs[i], kinds[i] = ref.Provider.String(), string(ref.ExternalID), ref.Kind.String()
	}
	rows, err := r.pool.Query(ctx, factsForSQL, providers, externalIDs, kinds)
	if err != nil {
		return nil, fmt.Errorf("query item facts: %w", err)
	}
	stored, err := pgx.CollectRows(rows, pgx.RowToStructByPos[storedFact])
	if err != nil {
		return nil, fmt.Errorf("scan item facts: %w", err)
	}
	for _, s := range stored {
		kind, err := domain.ParseResultKind(s.Kind)
		if err != nil {
			continue
		}
		ref := domain.SourceRef{Provider: domain.Provider(s.Provider), ExternalID: domain.ProviderExternalID(s.ExternalID), Kind: kind}
		found[ref] = found[ref].With(kind, s.Value)
	}
	return found, nil
}

const recordingsOfISRCsSQL = `
	SELECT f.value, f.external_id
	FROM search_item_facts f
	WHERE f.provider = $1 AND f.item_kind = 'track' AND f.scheme = 'isrc'
	  AND f.value = ANY($2::text[]) AND f.retracted_at IS NULL`

func (r *PostgresFactsRepository) RecordingsOfISRCs(ctx context.Context, isrcs []string) (domain.RecordingIndex, error) {
	index := domain.RecordingIndex{}
	if len(isrcs) == 0 {
		return index, nil
	}
	rows, err := r.pool.Query(ctx, recordingsOfISRCsSQL, domain.ProviderMusicBrainz.String(), isrcs)
	if err != nil {
		return nil, fmt.Errorf("query the recordings of ISRCs: %w", err)
	}
	pairs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[recordingOfISRC])
	if err != nil {
		return nil, fmt.Errorf("scan the recordings of ISRCs: %w", err)
	}
	for _, p := range pairs {
		index.Add(p.ISRC, p.Recording)
	}
	return index, nil
}

type recordingOfISRC struct {
	ISRC      string
	Recording string
}

type storedFact struct {
	Provider   string
	ExternalID string
	Kind       string
	Scheme     string
	Value      string
}

const (
	schemeISRC = "isrc"
	schemeUPC  = "upc"
)

const lockFactsSQL = `
	SELECT pg_advisory_xact_lock(hashtextextended(g.key, 0))
	FROM (
		SELECT DISTINCT o.provider || E'\x1f' || o.external_id || E'\x1f' || o.item_kind || E'\x1f' || o.scheme AS key
		FROM unnest($1::text[], $2::text[], $3::text[], $4::text[]) AS o(provider, external_id, item_kind, scheme)
		ORDER BY key) AS g`

const upsertFactsSQL = `
	INSERT INTO search_item_facts (provider, external_id, item_kind, scheme, value, origin, first_seen, last_seen)
	SELECT o.provider, o.external_id, o.item_kind, o.scheme, o.value, o.origin, $7, $7
	FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[])
	  AS o(provider, external_id, item_kind, scheme, value, origin)
	ORDER BY o.provider, o.external_id, o.item_kind, o.scheme, o.value
	ON CONFLICT (provider, external_id, item_kind, scheme, value)
	DO UPDATE SET last_seen = EXCLUDED.last_seen, origin = EXCLUDED.origin, retracted_at = NULL`

const retractFactsSQL = `
	UPDATE search_item_facts f SET retracted_at = $7
	FROM (SELECT DISTINCT provider, external_id, item_kind, scheme, origin
	      FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[])
	        AS o(provider, external_id, item_kind, scheme, value, origin)) AS seen
	WHERE f.provider = seen.provider AND f.external_id = seen.external_id AND f.item_kind = seen.item_kind
	  AND f.scheme = seen.scheme AND f.origin = seen.origin AND f.retracted_at IS NULL
	  AND NOT EXISTS (
		SELECT 1 FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[])
		  AS kept(provider, external_id, item_kind, scheme, value)
		WHERE kept.provider = f.provider AND kept.external_id = f.external_id AND kept.item_kind = f.item_kind
		  AND kept.scheme = f.scheme AND kept.value = f.value)`

type factColumns struct {
	provider, externalID, kind, scheme, value, origin []string
	seen                                              map[[5]string]bool
}

func (c *factColumns) add(o domain.Observation, scheme, value string) {
	key := [5]string{o.Ref.Provider.String(), string(o.Ref.ExternalID), o.Ref.Kind.String(), scheme, value}
	if c.seen[key] {
		return
	}
	c.seen[key] = true
	c.provider = append(c.provider, key[0])
	c.externalID = append(c.externalID, key[1])
	c.kind = append(c.kind, key[2])
	c.scheme = append(c.scheme, scheme)
	c.value = append(c.value, value)
	c.origin = append(c.origin, string(o.Origin))
}

func (c *factColumns) sorted() *factColumns {
	order := make([]int, len(c.value))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(c.provider[a], c.provider[b]),
			cmp.Compare(c.externalID[a], c.externalID[b]),
			cmp.Compare(c.kind[a], c.kind[b]),
			cmp.Compare(c.scheme[a], c.scheme[b]),
			cmp.Compare(c.value[a], c.value[b]),
		)
	})
	out := &factColumns{seen: c.seen}
	for _, i := range order {
		out.provider = append(out.provider, c.provider[i])
		out.externalID = append(out.externalID, c.externalID[i])
		out.kind = append(out.kind, c.kind[i])
		out.scheme = append(out.scheme, c.scheme[i])
		out.value = append(out.value, c.value[i])
		out.origin = append(out.origin, c.origin[i])
	}
	return out
}

func columnsOf(observations []domain.Observation) *factColumns {
	columns := &factColumns{seen: make(map[[5]string]bool)}
	for _, o := range observations {
		cleaned, ok := o.Cleaned()
		if !ok {
			continue
		}
		for _, v := range cleaned.Facts.ISRCs {
			columns.add(cleaned, schemeISRC, v)
		}
		for _, v := range cleaned.Facts.UPCs {
			columns.add(cleaned, schemeUPC, v)
		}
	}
	return columns
}

func (r *PostgresFactsRepository) Observe(ctx context.Context, observations []domain.Observation) error {
	c := columnsOf(observations).sorted()
	if len(c.value) == 0 {
		return nil
	}
	args := []any{c.provider, c.externalID, c.kind, c.scheme, c.value, c.origin, r.now().UTC()}
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, lockFactsSQL, c.provider, c.externalID, c.kind, c.scheme); err != nil {
			return fmt.Errorf("lock item facts: %w", err)
		}
		if _, err := tx.Exec(ctx, upsertFactsSQL, args...); err != nil {
			return fmt.Errorf("upsert item facts: %w", err)
		}
		if _, err := tx.Exec(ctx, retractFactsSQL, args...); err != nil {
			return fmt.Errorf("retract item facts: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("observe item facts: %w", err)
	}
	return nil
}
