package persistence

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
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
	_ ports.ListeningSignalStore     = (*PostgresEventStore)(nil)
	_ ports.DiscographyQualityReader = (*PostgresEventStore)(nil)
	_ ports.DeletedUserDataEraser    = (*PostgresEventStore)(nil)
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

func (r *PostgresEventStore) Append(ctx context.Context, event domain.InteractionEvent) error {
	payload := event.Payload
	if payload == nil {
		payload = domain.EventPayload{}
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
		domain.InteractionTypeSearchPerformed.String(), correlationID, event.Platform, event.AppVersion,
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
	LIMIT $3`, domain.PayloadKeyZeroResult)

func (r *PostgresEventStore) NoResultSearches(ctx context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	rows, err := r.pool.Query(ctx, zeroResultQueriesSQL,
		domain.InteractionTypeSearchPerformed.String(), since, limit,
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
			THEN (payload->>'%[1]s')::boolean ELSE false END`, domain.PayloadKeyZeroResult)

func (r *PostgresEventStore) ZeroResultTotal(ctx context.Context, since time.Time) (int, error) {
	var total int
	err := r.pool.QueryRow(ctx, zeroResultTotalSQL,
		domain.InteractionTypeSearchPerformed.String(), since,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("count zero-result events: %w", err)
	}
	return total, nil
}

var nonZeroNoClickQueriesSQL = fmt.Sprintf(`SELECT e.query_norm, COUNT(*) AS cnt
	FROM search_events e
	WHERE e.event_type = $1
		AND e.occurred_at >= $2
		AND e.query_norm IS NOT NULL
		AND CASE WHEN jsonb_typeof(e.payload->'%[1]s') = 'boolean'
			THEN NOT (e.payload->>'%[1]s')::boolean ELSE false END
		AND NOT EXISTS (
			SELECT 1 FROM search_events c
			JOIN search_events s
				ON s.search_id = c.search_id
				AND s.user_id = c.user_id
				AND s.event_type = $1
			WHERE c.event_type = $4
				AND s.query_norm = e.query_norm
				AND c.occurred_at >= $2
		)
	GROUP BY e.query_norm
	ORDER BY cnt DESC
	LIMIT $3`, domain.PayloadKeyZeroResult)

func (r *PostgresEventStore) NonZeroNoClickQueries(ctx context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	rows, err := r.pool.Query(ctx, nonZeroNoClickQueriesSQL,
		domain.InteractionTypeSearchPerformed.String(), since, limit,
		domain.InteractionTypeResultClicked.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("query no-click events: %w", err)
	}
	return scanQueryCounts(rows)
}

const shortDwellThresholdMs = 20000

const perUserSignalCap = 3

const shownResultWindow = 24 * time.Hour

var satisfactionSignalsSQL = fmt.Sprintf(`SELECT sig, SUM(user_score)::float8 AS score
	FROM (
		SELECT ev.payload->>'%[1]s' AS sig,
			ev.user_id,
			LEAST(COUNT(*) FILTER (WHERE ev.event_type IN ($5, $7)), $3)
			- LEAST(COUNT(*) FILTER (WHERE ev.event_type = $6
				AND CASE WHEN jsonb_typeof(ev.payload->'%[2]s') = 'number'
					THEN (ev.payload->>'%[2]s')::numeric < $2 ELSE false END), $3) AS user_score
		FROM search_events ev
		WHERE ev.occurred_at >= $1
			AND ev.event_type IN ($5, $6, $7)
			AND COALESCE(ev.payload->>'%[1]s', '') <> ''
			AND EXISTS (
				SELECT 1 FROM search_events sp
				WHERE sp.user_id = ev.user_id
					AND sp.event_type = $8
					AND sp.occurred_at <= ev.occurred_at + interval '1 minute'
					AND sp.occurred_at >= ev.occurred_at - ($4 * interval '1 second')
					AND sp.payload->'%[3]s' @> jsonb_build_array(ev.payload->>'%[1]s')
			)
		GROUP BY sig, ev.user_id
	) per_user
	GROUP BY sig
	HAVING SUM(user_score) <> 0`,
	domain.PayloadKeyResultSignature, domain.PayloadKeyDwellMs, domain.PayloadKeyShownSignatures)

func (r *PostgresEventStore) SatisfactionSignals(ctx context.Context, since time.Time) ([]ports.BehavioralSignal, error) {
	rows, err := r.pool.Query(ctx, satisfactionSignalsSQL,
		since, shortDwellThresholdMs, perUserSignalCap, int64(shownResultWindow/time.Second),
		domain.InteractionTypePlay.String(),
		domain.InteractionTypeSkip.String(),
		domain.InteractionTypeCompleted.String(),
		domain.InteractionTypeSearchPerformed.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("query satisfaction signals: %w", err)
	}
	collected, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ports.BehavioralSignal, error) {
		var sig ports.BehavioralSignal
		if err := row.Scan(&sig.ResultSignature, &sig.Score); err != nil {
			return sig, fmt.Errorf("scan satisfaction signal: %w", err)
		}
		return sig, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect satisfaction signals: %w", err)
	}
	return collected, nil
}

const abandonedSearchesSQL = `SELECT sp.query_norm, COUNT(*) AS cnt
	FROM search_events sp
	WHERE sp.event_type = $3
		AND sp.occurred_at >= $1
		AND sp.query_norm IS NOT NULL
		AND NOT EXISTS (
			SELECT 1 FROM search_events c
			WHERE c.event_type = $4
				AND c.search_id = sp.search_id
		)
		AND EXISTS (
			SELECT 1 FROM search_events nxt
			WHERE nxt.event_type = $3
				AND nxt.user_id = sp.user_id
				AND NOT starts_with(nxt.query_norm, sp.query_norm)
				AND NOT starts_with(sp.query_norm, nxt.query_norm)
				AND nxt.occurred_at > sp.occurred_at
				AND nxt.occurred_at <= sp.occurred_at + interval '60 seconds'
		)
	GROUP BY sp.query_norm
	ORDER BY cnt DESC
	LIMIT $2`

func (r *PostgresEventStore) AbandonedSearches(ctx context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	rows, err := r.pool.Query(ctx, abandonedSearchesSQL,
		since, limit,
		domain.InteractionTypeSearchPerformed.String(),
		domain.InteractionTypeResultClicked.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("query abandoned searches: %w", err)
	}
	return scanQueryCounts(rows)
}

const eraseEventsOfDeletedIdentitiesSQL = `
	DELETE FROM search_events e
	WHERE EXISTS (SELECT 1 FROM auth_user_ids)
	  AND e.user_id <> $1
	  AND NOT EXISTS (SELECT 1 FROM auth_user_ids u WHERE u.id = e.user_id)`

func (r *PostgresEventStore) EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error) {
	return eraseRowsOfDeletedIdentities(ctx, r.pool,
		"erase events of deleted identities", eraseEventsOfDeletedIdentitiesSQL)
}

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
	domain.PayloadKeyArtistRef, domain.PayloadKeyReleases, domain.PayloadKeySingleProvider,
	domain.PayloadKeySingleProviderNoId, domain.PayloadKeyProviderCounts)

func (r *PostgresEventStore) DiscographyQuality(ctx context.Context, since time.Time, groupBy ports.DiscographyGroupBy, limit int) ([]ports.DiscographyCase, error) {
	rows, err := r.pool.Query(ctx, discographyLatestSQL,
		domain.InteractionTypeDiscographyObserved.String(), since, limit,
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
		AND occurred_at >= $2`, domain.PayloadKeySingleProviderNoId)

func (r *PostgresEventStore) SuspectRate(ctx context.Context, since time.Time) (ports.DiscographySuspectRate, error) {
	var (
		opens, suspectOpens int
		lastSample          *time.Time
	)
	err := r.pool.QueryRow(ctx, discographySuspectRateSQL,
		domain.InteractionTypeDiscographyObserved.String(), since,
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
	eventType domain.InteractionType
	window    time.Duration
}{
	{domain.InteractionTypeSearchPerformed, aggregateEventRetention},
	{domain.InteractionTypeResultClicked, aggregateEventRetention},
	{domain.InteractionTypePlay, aggregateEventRetention},
	{domain.InteractionTypeSkip, aggregateEventRetention},
	{domain.InteractionTypeCompleted, aggregateEventRetention},
	{domain.InteractionTypeLibraryAdd, aggregateEventRetention},
	{domain.InteractionTypeWrongAlbum, aggregateEventRetention},
	{domain.InteractionTypeResultsShown, writeOnlyEventRetention},
	{domain.InteractionTypeSearchFailed, writeOnlyEventRetention},
	{domain.InteractionTypeSearchDegraded, writeOnlyEventRetention},
	{domain.InteractionTypePlaybackHealth, writeOnlyEventRetention},
	{domain.InteractionTypeDetailHealth, writeOnlyEventRetention},
	{domain.InteractionTypeAcquisitionUi, writeOnlyEventRetention},
	{domain.InteractionTypeClientError, writeOnlyEventRetention},
	{domain.InteractionTypeUserAction, writeOnlyEventRetention},
	{domain.InteractionTypeFailureShown, writeOnlyEventRetention},
	{domain.InteractionTypeSseReconnect, writeOnlyEventRetention},
	{domain.InteractionTypeOutboxFlushFailed, writeOnlyEventRetention},
	{domain.InteractionTypeDownloadFailed, writeOnlyEventRetention},
	{domain.InteractionTypeAuthFailed, writeOnlyEventRetention},
	{domain.InteractionTypeScreenView, writeOnlyEventRetention},
	{domain.InteractionTypePlayStart, writeOnlyEventRetention},
	{domain.InteractionTypeActionPerformed, writeOnlyEventRetention},
	{domain.InteractionTypeSearchSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeSuggestRequested, writeOnlyEventRetention},
	{domain.InteractionTypeSuggestionsShown, writeOnlyEventRetention},
	{domain.InteractionTypeSuggestionPicked, writeOnlyEventRetention},
	{domain.InteractionTypeResultPicked, writeOnlyEventRetention},
	{domain.InteractionTypeSearchEnded, writeOnlyEventRetention},
	{domain.InteractionTypeScrolledToEndOfPage, writeOnlyEventRetention},
	{domain.InteractionTypeResultTapped, writeOnlyEventRetention},
	{domain.InteractionTypeDetailShown, writeOnlyEventRetention},
	{domain.InteractionTypeDetailSettled, writeOnlyEventRetention},
	{domain.InteractionTypeDetailLeft, writeOnlyEventRetention},
	{domain.InteractionTypeAddTapped, writeOnlyEventRetention},
	{domain.InteractionTypeRowShowsAdded, writeOnlyEventRetention},
	{domain.InteractionTypeTrackCreatedResponse, writeOnlyEventRetention},
	{domain.InteractionTypeLibraryOpened, writeOnlyEventRetention},
	{domain.InteractionTypeLibraryFirstPageShown, writeOnlyEventRetention},
	{domain.InteractionTypeListEndNear, writeOnlyEventRetention},
	{domain.InteractionTypeNextPageShown, writeOnlyEventRetention},
	{domain.InteractionTypeTrackRowShown, writeOnlyEventRetention},
	{domain.InteractionTypePlaylistChangeRequested, writeOnlyEventRetention},
	{domain.InteractionTypePlaylistChangeFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSelectionActionConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeSelectionActionFinished, writeOnlyEventRetention},
	{domain.InteractionTypeTrackSaveRequested, writeOnlyEventRetention},
	{domain.InteractionTypeTrackPlayable, writeOnlyEventRetention},
	{domain.InteractionTypeAcquireFinished, writeOnlyEventRetention},
	{domain.InteractionTypeRetryTapped, writeOnlyEventRetention},
	{domain.InteractionTypeDownloadBarShowsTrackName, writeOnlyEventRetention},
	{domain.InteractionTypeServerStateChanged, writeOnlyEventRetention},
	{domain.InteractionTypeStatusShown, writeOnlyEventRetention},
	{domain.InteractionTypeClearHistoryConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeHistoryClearFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSearchHistoryRead, writeOnlyEventRetention},
	{domain.InteractionTypeBackfillTapped, writeOnlyEventRetention},
	{domain.InteractionTypeBackfillFinished, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveDownloadsConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveResultShown, writeOnlyEventRetention},
	{domain.InteractionTypeSaveRequested, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveRequested, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSigninSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeSessionEstablished, writeOnlyEventRetention},
	{domain.InteractionTypeOauthStarted, writeOnlyEventRetention},
	{domain.InteractionTypeOauthReturned, writeOnlyEventRetention},
	{domain.InteractionTypeOauthFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSignupSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeSignupResult, writeOnlyEventRetention},
	{domain.InteractionTypeMailRequestSent, writeOnlyEventRetention},
	{domain.InteractionTypeMailHandoffReported, writeOnlyEventRetention},
	{domain.InteractionTypeRecoverSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeCheckEmailNoticeShown, writeOnlyEventRetention},
	{domain.InteractionTypeAuthLinkOpened, writeOnlyEventRetention},
	{domain.InteractionTypeLinkOutcomeShown, writeOnlyEventRetention},
	{domain.InteractionTypePasswordSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypePasswordUpdated, writeOnlyEventRetention},
	{domain.InteractionTypeOthersRevokeFinished, writeOnlyEventRetention},
	{domain.InteractionTypeAppOpened, writeOnlyEventRetention},
	{domain.InteractionTypeSessionResolved, writeOnlyEventRetention},
	{domain.InteractionTypeRefreshStarted, writeOnlyEventRetention},
	{domain.InteractionTypeRefreshDone, writeOnlyEventRetention},
	{domain.InteractionTypeRefreshFailed, writeOnlyEventRetention},
	{domain.InteractionTypeSessionState, writeOnlyEventRetention},
	{domain.InteractionTypeSignoutConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeSignedOutScreenShown, writeOnlyEventRetention},
	{domain.InteractionTypeSignoutFinished, writeOnlyEventRetention},
	{domain.InteractionTypeProcessStarted, writeOnlyEventRetention},
	{domain.InteractionTypeAppUsable, writeOnlyEventRetention},
	{domain.InteractionTypeFirstFrame, writeOnlyEventRetention},
	{domain.InteractionTypeAppForegrounded, writeOnlyEventRetention},
	{domain.InteractionTypeAppBackgrounded, writeOnlyEventRetention},
	{domain.InteractionTypeNavTapped, writeOnlyEventRetention},
	{domain.InteractionTypeScreenContentVisible, writeOnlyEventRetention},
	{domain.InteractionTypePageHidden, writeOnlyEventRetention},
	{domain.InteractionTypeForegroundHourCounted, writeOnlyEventRetention},
	{domain.InteractionTypeAnimationSampled, writeOnlyEventRetention},
	{domain.InteractionTypeSessionStarted, writeOnlyEventRetention},
	{domain.InteractionTypeSessionEnded, writeOnlyEventRetention},
	{domain.InteractionTypeUserDayEnded, writeOnlyEventRetention},
	{domain.InteractionTypePlayRequested, writeOnlyEventRetention},
	{domain.InteractionTypeAudioAudible, writeOnlyEventRetention},
	{domain.InteractionTypeTrackEnded, writeOnlyEventRetention},
	{domain.InteractionTypeTrackLeft, writeOnlyEventRetention},
	{domain.InteractionTypeQueueRestored, writeOnlyEventRetention},
	{domain.InteractionTypeSaveReady, writeOnlyEventRetention},
	{domain.InteractionTypeSaveFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSaveStateShown, writeOnlyEventRetention},
	{domain.InteractionTypeStorageShown, writeOnlyEventRetention},
	{domain.InteractionTypeSavedListShown, writeOnlyEventRetention},
	{domain.InteractionTypeSavedVerified, writeOnlyEventRetention},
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
		domain.InteractionTypeDiscographyObserved.String(), cutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("prune discography events: %w", err)
	}
	return tag.RowsAffected(), nil
}
