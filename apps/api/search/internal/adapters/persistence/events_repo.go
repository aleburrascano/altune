package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	_ ports.EventStore               = (*PostgresEventStore)(nil)
	_ ports.EventQuery               = (*PostgresEventStore)(nil)
	_ ports.DiscographyQualityReader = (*PostgresEventStore)(nil)
	_ ports.DeletedUserDataEraser    = (*PostgresEventStore)(nil)
	_ ports.TapReader                = (*PostgresEventStore)(nil)
)

type PostgresEventStore struct {
	pool *pgxpool.Pool
	now  clock.Func
}

func NewPostgresEventStore(pool *pgxpool.Pool, now clock.Func) *PostgresEventStore {
	if now == nil {
		panic("persistence.NewPostgresEventStore: a clock is required")
	}
	return &PostgresEventStore{pool: pool, now: now}
}

const appendEventSQL = `INSERT INTO search_events
		(user_id, event_type, query_norm, search_id, event_id, client_occurred_at, payload, occurred_at, correlation_id, platform, app_version)
	VALUES ($1, $2::text,
		CASE WHEN $2::text = $9::text THEN (
			CASE WHEN EXISTS (
				SELECT 1 FROM search_history_cleared c
				WHERE c.user_id = $1 AND c.cleared_at > $8
			) THEN NULL ELSE $3::text END
		) ELSE (
			SELECT sp.query_norm FROM search_events sp
			WHERE sp.search_id = $4::uuid
				AND sp.user_id = $1
				AND sp.event_type = $9::text
			ORDER BY sp.occurred_at
			LIMIT 1
		) END,
		$4::uuid, $5, $6, $7, $8, $10, NULLIF($11::text, ''), NULLIF($12::text, ''))
	ON CONFLICT (user_id, event_id) WHERE event_id IS NOT NULL DO NOTHING`

func parseEventID(ctx context.Context, raw string) *uuid.UUID {
	if raw == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		slog.DebugContext(ctx, "telemetry.event_id_unparseable", "event_id", raw, logging.KeyError, err)
		return nil
	}
	return &id
}

func (r *PostgresEventStore) Append(ctx context.Context, event core.InteractionEvent) error {
	payload := event.Payload
	if payload == nil {
		payload = core.EventPayload{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal telemetry payload: %w", err)
	}

	var queryNorm *string
	if event.QueryNorm != "" {
		queryNorm = &event.QueryNorm
	}

	var searchID *uuid.UUID
	if id, parseErr := uuid.Parse(string(event.SearchId)); parseErr == nil {
		searchID = &id
	}

	eventID := parseEventID(ctx, string(event.EventId))

	var correlationID *string
	if !event.CorrelationId.IsZero() {
		stored := event.CorrelationId.String()
		correlationID = &stored
	}

	var clientOccurredAt *time.Time
	if !event.ClientOccurredAt.IsZero() {
		t := event.ClientOccurredAt.UTC()
		clientOccurredAt = &t
	}

	occurredAt := event.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = r.now().UTC()
	}

	err = execUnderSearchTextLock(ctx, r.pool, event.UserId.UUID(), appendEventSQL,
		event.UserId.UUID(), event.Type.String(), queryNorm, searchID, eventID, clientOccurredAt, string(payloadJSON), occurredAt,
		core.InteractionTypeSearchPerformed.String(), correlationID, event.Platform, event.AppVersion,
	)
	if err != nil {
		return fmt.Errorf("append telemetry event: %w", err)
	}
	return nil
}

var zeroResultQueriesSQL = fmt.Sprintf(`SELECT query_norm, COUNT(*) AS cnt
	FROM search_events
	WHERE event_type = $1
		AND occurred_at >= $2
		AND query_norm IS NOT NULL
		AND CASE WHEN jsonb_typeof(payload->'%[1]s') = 'boolean'
			THEN (payload->>'%[1]s')::boolean ELSE false END
	GROUP BY query_norm
	ORDER BY cnt DESC
	LIMIT $3`, core.PayloadKeyZeroResult)

func (r *PostgresEventStore) NoResultSearches(ctx context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	rows, err := r.pool.Query(ctx, zeroResultQueriesSQL,
		core.InteractionTypeSearchPerformed.String(), since, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query zero-result events: %w", err)
	}
	return scanQueryCounts(rows)
}

var zeroResultTotalSQL = fmt.Sprintf(`SELECT COUNT(*)
	FROM search_events
	WHERE event_type = $1
		AND occurred_at >= $2
		AND query_norm IS NOT NULL
		AND CASE WHEN jsonb_typeof(payload->'%[1]s') = 'boolean'
			THEN (payload->>'%[1]s')::boolean ELSE false END`, core.PayloadKeyZeroResult)

func (r *PostgresEventStore) ZeroResultTotal(ctx context.Context, since time.Time) (int, error) {
	var total int
	err := r.pool.QueryRow(ctx, zeroResultTotalSQL,
		core.InteractionTypeSearchPerformed.String(), since,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("count zero-result events: %w", err)
	}
	return total, nil
}

const eraseEventsOfDeletedIdentitiesSQL = `
	DELETE FROM search_events e
	WHERE EXISTS (SELECT 1 FROM auth_user_ids)
	  AND e.user_id <> $1
	  AND NOT EXISTS (SELECT 1 FROM auth_user_ids u WHERE u.id = e.user_id)
	RETURNING e.search_id`

const eraseTrainingRecordsOfSearchesSQL = `DELETE FROM search_training_records WHERE search_id = ANY($1::uuid[])`

func (r *PostgresEventStore) EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error) {
	var erased int64
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, eraseEventsOfDeletedIdentitiesSQL, ids.SystemUserId().UUID())
		if err != nil {
			return fmt.Errorf("delete the events: %w", err)
		}
		searches, err := pgx.CollectRows(rows, pgx.RowTo[*uuid.UUID])
		if err != nil {
			return fmt.Errorf("collect the deleted events: %w", err)
		}
		erased = int64(len(searches))
		var gone []uuid.UUID
		for _, id := range searches {
			if id != nil {
				gone = append(gone, *id)
			}
		}
		if _, err := tx.Exec(ctx, eraseTrainingRecordsOfSearchesSQL, gone); err != nil {
			return fmt.Errorf("delete the training records: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, database.WrapUnreadable("erase events of deleted identities", core.ErrIdentityStoreUnavailable, err)
	}
	return erased, nil
}

const eraseTrainingRecordsOfUserSQL = `
	DELETE FROM search_training_records
	WHERE search_id IN (SELECT search_id FROM search_events WHERE user_id = $1 AND search_id IS NOT NULL)`

const eraseEventSearchTextOfUserSQL = `
	UPDATE search_events
	SET query_norm = NULL
	WHERE user_id = $1 AND query_norm IS NOT NULL`

func scanQueryCounts(rows pgx.Rows) ([]ports.QueryCount, error) {
	collected, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ports.QueryCount, error) {
		var qc ports.QueryCount
		if err := row.Scan(&qc.QueryNorm, &qc.Count); err != nil {
			return qc, fmt.Errorf("scan query count: %w", err)
		}
		return qc, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect query counts: %w", err)
	}
	return collected, nil
}

const shownSlatesCTE = `shown AS (
		SELECT DISTINCT ON (search_id) search_id, query_norm, payload->'%[1]s' AS signatures
		FROM search_events
		WHERE event_type = $1
			AND search_id IS NOT NULL
			AND query_norm IS NOT NULL
			AND jsonb_typeof(payload->'%[1]s') = 'array'
		ORDER BY search_id, occurred_at
	)`

var tapsSQL = fmt.Sprintf(`WITH `+shownSlatesCTE+`,
	signals AS (
		SELECT search_id,
			query_norm,
			COALESCE(payload->>'kind', '') AS kind,
			payload->>'%[2]s' AS signature,
			CASE WHEN payload->>'position' ~ '^[0-9]{1,4}$' THEN (payload->>'position')::int ELSE 0 END AS position,
			occurred_at AS tapped_at
		FROM search_events
		WHERE event_type = $2
			AND query_norm IS NOT NULL
			AND search_id IS NOT NULL
			AND jsonb_typeof(payload->'%[2]s') = 'string'
			AND payload->>'%[2]s' <> ''
		UNION ALL
		SELECT p.search_id,
			s.query_norm,
			COALESCE(p.payload->>'kind', ''),
			p.payload->>'%[2]s',
			CASE WHEN p.payload->>'position' ~ '^[0-9]{1,4}$' THEN (p.payload->>'position')::int ELSE 0 END,
			p.occurred_at
		FROM search_events p
		JOIN shown s ON s.search_id = p.search_id
		WHERE p.event_type = $3
			AND p.payload->>'via' IN ('click', 'library_add')
			AND jsonb_typeof(p.payload->'%[2]s') = 'string'
			AND p.payload->>'%[2]s' <> ''
	)
	SELECT DISTINCT ON (search_id, signature) search_id, query_norm, kind, signature, position, tapped_at
	FROM signals
	ORDER BY search_id, signature, tapped_at`, core.PayloadKeyShownSignatures, core.PayloadKeyResultSignature)

var refusalsSQL = fmt.Sprintf(`WITH `+shownSlatesCTE+`
	SELECT DISTINCT ON (e.search_id) e.search_id, s.query_norm, s.signatures->>0, e.occurred_at
	FROM search_events e
	JOIN shown s ON s.search_id = e.search_id
	WHERE e.event_type = $2
		AND e.payload->>'no_pick' = 'true'
		AND jsonb_typeof(e.payload->'refined_ms') = 'number'
		AND s.signatures->>0 IS NOT NULL
		AND NOT EXISTS (
			SELECT 1 FROM search_events p
			WHERE p.search_id = e.search_id AND p.event_type IN ($3, $4)
		)
	ORDER BY e.search_id, e.occurred_at`, core.PayloadKeyShownSignatures)

var lostTapsSQL = fmt.Sprintf(`SELECT count(*) FROM (
		SELECT search_id FROM search_events
		WHERE search_id IS NOT NULL
			AND ((event_type = $2 AND jsonb_typeof(payload->'%[1]s') = 'string' AND payload->>'%[1]s' <> '')
				OR (event_type = $3 AND payload->>'via' IN ('click', 'library_add') AND jsonb_typeof(payload->'%[1]s') = 'string' AND payload->>'%[1]s' <> '')
				OR (event_type = $4 AND payload->>'no_pick' = 'false'))
		GROUP BY search_id
	) evidence
	WHERE evidence.search_id NOT IN (SELECT search_id FROM (%[2]s) readable)
		AND NOT EXISTS (
			SELECT 1 FROM search_training_records r WHERE r.search_id = evidence.search_id AND r.label = 'tap'
		)`, core.PayloadKeyResultSignature, tapsSQL)

func (r *PostgresEventStore) Signals(ctx context.Context) (core.Signals, error) {
	taps, err := r.readTaps(ctx)
	if err != nil {
		return core.Signals{}, err
	}
	refusals, err := r.readRefusals(ctx)
	if err != nil {
		return core.Signals{}, err
	}
	lost, err := r.countLostTaps(ctx)
	if err != nil {
		return core.Signals{}, err
	}
	return core.Signals{Taps: taps, Refusals: refusals, Lost: lost}, nil
}

func (r *PostgresEventStore) countLostTaps(ctx context.Context) (int, error) {
	var lost int
	err := r.pool.QueryRow(ctx, lostTapsSQL,
		core.InteractionTypeSearchPerformed.String(), core.InteractionTypeResultClicked.String(),
		core.InteractionTypeResultPicked.String(), core.InteractionTypeSearchEnded.String()).Scan(&lost)
	if err != nil {
		return 0, fmt.Errorf("count taps that can no longer be captured: %w", err)
	}
	return lost, nil
}

func (r *PostgresEventStore) readTaps(ctx context.Context) ([]core.Tap, error) {
	rows, err := r.pool.Query(ctx, tapsSQL,
		core.InteractionTypeSearchPerformed.String(), core.InteractionTypeResultClicked.String(), core.InteractionTypeResultPicked.String())
	if err != nil {
		return nil, fmt.Errorf("query result taps: %w", err)
	}
	taps, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (core.Tap, error) {
		var (
			t        core.Tap
			searchID uuid.UUID
		)
		if err := row.Scan(&searchID, &t.QueryNorm, &t.Kind, &t.Signature, &t.Position, &t.At); err != nil {
			return core.Tap{}, fmt.Errorf("scan a result tap: %w", err)
		}
		t.SearchID = core.SearchID(searchID.String())
		t.At = t.At.UTC()
		return t, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect result taps: %w", err)
	}
	return taps, nil
}

func (r *PostgresEventStore) readRefusals(ctx context.Context) ([]core.Refusal, error) {
	rows, err := r.pool.Query(ctx, refusalsSQL,
		core.InteractionTypeSearchPerformed.String(), core.InteractionTypeSearchEnded.String(),
		core.InteractionTypeResultClicked.String(), core.InteractionTypeResultPicked.String())
	if err != nil {
		return nil, fmt.Errorf("query refused results: %w", err)
	}
	refusals, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (core.Refusal, error) {
		var (
			f        core.Refusal
			searchID uuid.UUID
		)
		if err := row.Scan(&searchID, &f.QueryNorm, &f.Signature, &f.At); err != nil {
			return core.Refusal{}, fmt.Errorf("scan a refused result: %w", err)
		}
		f.SearchID = core.SearchID(searchID.String())
		f.At = f.At.UTC()
		return f, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect refused results: %w", err)
	}
	return refusals, nil
}

var discographyLatestSQL = fmt.Sprintf(`SELECT artist_ref, releases, single_provider, single_provider_no_id, provider_counts, occurred_at
	FROM (
		SELECT DISTINCT ON (payload->>'%[1]s')
			COALESCE(payload->>'%[1]s', '') AS artist_ref,
			CASE WHEN jsonb_typeof(payload->'%[2]s') = 'number'
				THEN (payload->>'%[2]s')::int ELSE 0 END AS releases,
			CASE WHEN jsonb_typeof(payload->'%[3]s') = 'number'
				THEN (payload->>'%[3]s')::int ELSE 0 END AS single_provider,
			CASE WHEN jsonb_typeof(payload->'%[4]s') = 'number'
				THEN (payload->>'%[4]s')::int ELSE 0 END AS single_provider_no_id,
			CASE WHEN jsonb_typeof(payload->'%[5]s') = 'object'
				THEN payload->'%[5]s' ELSE '{}'::jsonb END AS provider_counts,
			occurred_at
		FROM search_events
		WHERE event_type = $1
			AND occurred_at >= $2
		ORDER BY payload->>'%[1]s', occurred_at DESC
	) latest
	ORDER BY
		CASE WHEN releases > 0 THEN single_provider_no_id::float8 / releases ELSE 0 END DESC,
		CASE WHEN releases > 0 THEN single_provider::float8 / releases ELSE 0 END DESC,
		releases DESC,
		occurred_at DESC
	LIMIT $3`,
	core.PayloadKeyArtistRef, core.PayloadKeyReleases, core.PayloadKeySingleProvider,
	core.PayloadKeySingleProviderNoId, core.PayloadKeyProviderCounts)

func (r *PostgresEventStore) DiscographyQuality(ctx context.Context, since time.Time, groupBy ports.DiscographyGroupBy, limit int) ([]ports.DiscographyCase, error) {
	rows, err := r.pool.Query(ctx, discographyLatestSQL,
		core.InteractionTypeDiscographyObserved.String(), since, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query discography quality: %w", err)
	}
	cases, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ports.DiscographyCase, error) {
		var (
			c              ports.DiscographyCase
			providerCounts []byte
		)
		if err := row.Scan(&c.ArtistRef, &c.Releases, &c.SingleProvider, &c.SingleProviderNoID, &providerCounts, &c.LastSeen); err != nil {
			return ports.DiscographyCase{}, fmt.Errorf("scan discography case: %w", err)
		}
		c.ProviderCounts = map[string]int{}
		if err := json.Unmarshal(providerCounts, &c.ProviderCounts); err != nil {
			c.ProviderCounts = map[string]int{}
		}
		return c, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect discography cases: %w", err)
	}
	r0, err := Rank(cases, groupBy)
	if err != nil {
		return r0, fmt.Errorf("rank: %w", err)
	}
	return r0, nil
}

var discographySuspectRateSQL = fmt.Sprintf(`SELECT
		COUNT(*) AS opens,
		COUNT(*) FILTER (
			WHERE CASE WHEN jsonb_typeof(payload->'%[1]s') = 'number'
				THEN (payload->>'%[1]s')::int > 0 ELSE false END
		) AS suspect_opens,
		MAX(occurred_at) AS last_sample
	FROM search_events
	WHERE event_type = $1
		AND occurred_at >= $2`, core.PayloadKeySingleProviderNoId)

func (r *PostgresEventStore) SuspectRate(ctx context.Context, since time.Time) (ports.DiscographySuspectRate, error) {
	var (
		opens, suspectOpens int
		lastSample          *time.Time
	)
	err := r.pool.QueryRow(ctx, discographySuspectRateSQL,
		core.InteractionTypeDiscographyObserved.String(), since,
	).Scan(&opens, &suspectOpens, &lastSample)
	if err != nil {
		return ports.DiscographySuspectRate{}, fmt.Errorf("query discography suspect rate: %w", err)
	}
	out := ports.DiscographySuspectRate{}
	if opens > 0 {
		out.Rate = float64(suspectOpens) / float64(opens)
	}
	if lastSample != nil {
		out.LastSample = lastSample.UTC()
	}
	return out, nil
}

const discographyRetentionWindow = 400 * 24 * time.Hour

const pruneEventsByTypeSQL = `DELETE FROM search_events
	WHERE event_type = $1 AND occurred_at < $2`

const aggregateEventRetention = 90 * 24 * time.Hour

const AggregateEventRetention = aggregateEventRetention

const writeOnlyEventRetention = 30 * 24 * time.Hour

var eventRetention = []struct {
	eventType core.InteractionType
	window    time.Duration
}{
	{core.InteractionTypeSearchPerformed, aggregateEventRetention},
	{core.InteractionTypeResultClicked, aggregateEventRetention},
	{core.InteractionTypePlay, aggregateEventRetention},
	{core.InteractionTypeSkip, aggregateEventRetention},
	{core.InteractionTypeCompleted, aggregateEventRetention},
	{core.InteractionTypeLibraryAdd, aggregateEventRetention},
	{core.InteractionTypeWrongAlbum, aggregateEventRetention},
	{core.InteractionTypeResultsShown, writeOnlyEventRetention},
	{core.InteractionTypeSearchFailed, writeOnlyEventRetention},
	{core.InteractionTypeSearchDegraded, writeOnlyEventRetention},
	{core.InteractionTypePlaybackHealth, writeOnlyEventRetention},
	{core.InteractionTypeDetailHealth, writeOnlyEventRetention},
	{core.InteractionTypeAcquisitionUi, writeOnlyEventRetention},
	{core.InteractionTypeClientError, writeOnlyEventRetention},
	{core.InteractionTypeUserAction, writeOnlyEventRetention},
	{core.InteractionTypeFailureShown, writeOnlyEventRetention},
	{core.InteractionTypeSseReconnect, writeOnlyEventRetention},
	{core.InteractionTypeOutboxFlushFailed, writeOnlyEventRetention},
	{core.InteractionTypeDownloadFailed, writeOnlyEventRetention},
	{core.InteractionTypeAuthFailed, writeOnlyEventRetention},
	{core.InteractionTypeScreenView, writeOnlyEventRetention},
	{core.InteractionTypePlayStart, writeOnlyEventRetention},
	{core.InteractionTypeActionPerformed, writeOnlyEventRetention},
	{core.InteractionTypeSearchSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeSuggestRequested, writeOnlyEventRetention},
	{core.InteractionTypeSuggestionsShown, writeOnlyEventRetention},
	{core.InteractionTypeSuggestionPicked, writeOnlyEventRetention},
	{core.InteractionTypeResultPicked, writeOnlyEventRetention},
	{core.InteractionTypeSearchEnded, writeOnlyEventRetention},
	{core.InteractionTypeScrolledToEndOfPage, writeOnlyEventRetention},
	{core.InteractionTypeResultTapped, writeOnlyEventRetention},
	{core.InteractionTypeDetailShown, writeOnlyEventRetention},
	{core.InteractionTypeDetailSettled, writeOnlyEventRetention},
	{core.InteractionTypeDetailLeft, writeOnlyEventRetention},
	{core.InteractionTypeAddTapped, writeOnlyEventRetention},
	{core.InteractionTypeRowShowsAdded, writeOnlyEventRetention},
	{core.InteractionTypeTrackCreatedResponse, writeOnlyEventRetention},
	{core.InteractionTypeLibraryOpened, writeOnlyEventRetention},
	{core.InteractionTypeLibraryFirstPageShown, writeOnlyEventRetention},
	{core.InteractionTypeListEndNear, writeOnlyEventRetention},
	{core.InteractionTypeNextPageShown, writeOnlyEventRetention},
	{core.InteractionTypeTrackRowShown, writeOnlyEventRetention},
	{core.InteractionTypePlaylistChangeRequested, writeOnlyEventRetention},
	{core.InteractionTypePlaylistChangeFinished, writeOnlyEventRetention},
	{core.InteractionTypeSelectionActionConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeSelectionActionFinished, writeOnlyEventRetention},
	{core.InteractionTypeTrackSaveRequested, writeOnlyEventRetention},
	{core.InteractionTypeTrackPlayable, writeOnlyEventRetention},
	{core.InteractionTypeAcquireFinished, writeOnlyEventRetention},
	{core.InteractionTypeRetryTapped, writeOnlyEventRetention},
	{core.InteractionTypeDownloadBarShowsTrackName, writeOnlyEventRetention},
	{core.InteractionTypeServerStateChanged, writeOnlyEventRetention},
	{core.InteractionTypeStatusShown, writeOnlyEventRetention},
	{core.InteractionTypeClearHistoryConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeHistoryClearFinished, writeOnlyEventRetention},
	{core.InteractionTypeSearchHistoryRead, writeOnlyEventRetention},
	{core.InteractionTypeBackfillTapped, writeOnlyEventRetention},
	{core.InteractionTypeBackfillFinished, writeOnlyEventRetention},
	{core.InteractionTypeRemoveDownloadsConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeRemoveResultShown, writeOnlyEventRetention},
	{core.InteractionTypeSaveRequested, writeOnlyEventRetention},
	{core.InteractionTypeRemoveRequested, writeOnlyEventRetention},
	{core.InteractionTypeRemoveFinished, writeOnlyEventRetention},
	{core.InteractionTypeSigninSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeSessionEstablished, writeOnlyEventRetention},
	{core.InteractionTypeOauthStarted, writeOnlyEventRetention},
	{core.InteractionTypeOauthReturned, writeOnlyEventRetention},
	{core.InteractionTypeOauthFinished, writeOnlyEventRetention},
	{core.InteractionTypeSignupSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeSignupResult, writeOnlyEventRetention},
	{core.InteractionTypeMailRequestSent, writeOnlyEventRetention},
	{core.InteractionTypeMailHandoffReported, writeOnlyEventRetention},
	{core.InteractionTypeRecoverSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeCheckEmailNoticeShown, writeOnlyEventRetention},
	{core.InteractionTypeAuthLinkOpened, writeOnlyEventRetention},
	{core.InteractionTypeLinkOutcomeShown, writeOnlyEventRetention},
	{core.InteractionTypePasswordSubmitted, writeOnlyEventRetention},
	{core.InteractionTypePasswordUpdated, writeOnlyEventRetention},
	{core.InteractionTypeOthersRevokeFinished, writeOnlyEventRetention},
	{core.InteractionTypeAppOpened, writeOnlyEventRetention},
	{core.InteractionTypeSessionResolved, writeOnlyEventRetention},
	{core.InteractionTypeRefreshStarted, writeOnlyEventRetention},
	{core.InteractionTypeRefreshDone, writeOnlyEventRetention},
	{core.InteractionTypeRefreshFailed, writeOnlyEventRetention},
	{core.InteractionTypeSessionState, writeOnlyEventRetention},
	{core.InteractionTypeSignoutConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeSignedOutScreenShown, writeOnlyEventRetention},
	{core.InteractionTypeSignoutFinished, writeOnlyEventRetention},
	{core.InteractionTypeProcessStarted, writeOnlyEventRetention},
	{core.InteractionTypeAppUsable, writeOnlyEventRetention},
	{core.InteractionTypeFirstFrame, writeOnlyEventRetention},
	{core.InteractionTypeAppForegrounded, writeOnlyEventRetention},
	{core.InteractionTypeAppBackgrounded, writeOnlyEventRetention},
	{core.InteractionTypeNavTapped, writeOnlyEventRetention},
	{core.InteractionTypeScreenContentVisible, writeOnlyEventRetention},
	{core.InteractionTypePageHidden, writeOnlyEventRetention},
	{core.InteractionTypeForegroundHourCounted, writeOnlyEventRetention},
	{core.InteractionTypeAnimationSampled, writeOnlyEventRetention},
	{core.InteractionTypeSessionStarted, writeOnlyEventRetention},
	{core.InteractionTypeSessionEnded, writeOnlyEventRetention},
	{core.InteractionTypeUserDayEnded, writeOnlyEventRetention},
	{core.InteractionTypePlayRequested, writeOnlyEventRetention},
	{core.InteractionTypeAudioAudible, writeOnlyEventRetention},
	{core.InteractionTypeTrackEnded, writeOnlyEventRetention},
	{core.InteractionTypeTrackLeft, writeOnlyEventRetention},
	{core.InteractionTypeQueueRestored, writeOnlyEventRetention},
	{core.InteractionTypeSaveReady, writeOnlyEventRetention},
	{core.InteractionTypeSaveFinished, writeOnlyEventRetention},
	{core.InteractionTypeSaveStateShown, writeOnlyEventRetention},
	{core.InteractionTypeStorageShown, writeOnlyEventRetention},
	{core.InteractionTypeSavedListShown, writeOnlyEventRetention},
	{core.InteractionTypeSavedVerified, writeOnlyEventRetention},
}

func (r *PostgresEventStore) PruneEvents(ctx context.Context, now time.Time) (int64, error) {
	var total int64
	for _, ret := range eventRetention {
		cutoff := now.UTC().Add(-ret.window)
		tag, err := r.pool.Exec(ctx, pruneEventsByTypeSQL, ret.eventType.String(), cutoff)
		if err != nil {
			return total, fmt.Errorf("prune %s events: %w", ret.eventType, err)
		}
		total += tag.RowsAffected()
	}
	return total, nil
}

func (r *PostgresEventStore) PruneDiscographyObserved(ctx context.Context, now time.Time) (int64, error) {
	cutoff := now.UTC().Add(-discographyRetentionWindow)
	tag, err := r.pool.Exec(ctx, pruneEventsByTypeSQL,
		core.InteractionTypeDiscographyObserved.String(), cutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("prune discography events: %w", err)
	}
	return tag.RowsAffected(), nil
}
