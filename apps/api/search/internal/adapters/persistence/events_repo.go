package persistence

import (
	eventcore "altune/api/search/internal/core/event"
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
	_ ports.EventStore            = (*PostgresEventStore)(nil)
	_ ports.EventQuery            = (*PostgresEventStore)(nil)
	_ ports.DeletedUserDataEraser = (*PostgresEventStore)(nil)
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

func (r *PostgresEventStore) Append(ctx context.Context, event eventcore.InteractionEvent) error {
	payload := event.Payload
	if payload == nil {
		payload = eventcore.EventPayload{}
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
		event.UserId.UUID(), event.Type.String(), queryNorm, searchID, eventID, clientOccurredAt, string(payloadJSON), occurredAt, eventcore.InteractionTypeSearchPerformed.
			String(), correlationID, event.Platform, event.AppVersion,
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
	LIMIT $3`, eventcore.PayloadKeyZeroResult)

func (r *PostgresEventStore) NoResultSearches(ctx context.Context, since time.Time, limit int) ([]ports.QueryCount, error) {
	rows, err := r.pool.Query(ctx, zeroResultQueriesSQL, eventcore.InteractionTypeSearchPerformed.
		String(), since, limit,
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
			THEN (payload->>'%[1]s')::boolean ELSE false END`, eventcore.PayloadKeyZeroResult)

func (r *PostgresEventStore) ZeroResultTotal(ctx context.Context, since time.Time) (int, error) {
	var total int
	err := r.pool.QueryRow(ctx, zeroResultTotalSQL, eventcore.InteractionTypeSearchPerformed.
		String(), since,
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
		return 0, database.WrapUnreadable("erase events of deleted identities", eventcore.ErrIdentityStoreUnavailable, err)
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

const pruneEventsByTypeSQL = `DELETE FROM search_events
	WHERE event_type = $1 AND occurred_at < $2`

const aggregateEventRetention = 90 * 24 * time.Hour

const AggregateEventRetention = aggregateEventRetention

const writeOnlyEventRetention = 30 * 24 * time.Hour

var eventRetention = []struct {
	eventType eventcore.InteractionType
	window    time.Duration
}{
	{eventcore.InteractionTypeSearchPerformed, aggregateEventRetention},
	{eventcore.InteractionTypeResultClicked, aggregateEventRetention},
	{eventcore.InteractionTypePlay, aggregateEventRetention},
	{eventcore.InteractionTypeSkip, aggregateEventRetention},
	{eventcore.InteractionTypeCompleted, aggregateEventRetention},
	{eventcore.InteractionTypeLibraryAdd, aggregateEventRetention},
	{eventcore.InteractionTypeWrongAlbum, aggregateEventRetention},
	{eventcore.InteractionTypeDiscographyObserved, writeOnlyEventRetention},
	{eventcore.InteractionTypeResultsShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchDegraded, writeOnlyEventRetention},
	{eventcore.InteractionTypePlaybackHealth, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailHealth, writeOnlyEventRetention},
	{eventcore.InteractionTypeAcquisitionUi, writeOnlyEventRetention},
	{eventcore.InteractionTypeClientError, writeOnlyEventRetention},
	{eventcore.InteractionTypeUserAction, writeOnlyEventRetention},
	{eventcore.InteractionTypeFailureShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSseReconnect, writeOnlyEventRetention},
	{eventcore.InteractionTypeOutboxFlushFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeDownloadFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeAuthFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeScreenView, writeOnlyEventRetention},
	{eventcore.InteractionTypePlayStart, writeOnlyEventRetention},
	{eventcore.InteractionTypeActionPerformed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSuggestRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeSuggestionsShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSuggestionPicked, writeOnlyEventRetention},
	{eventcore.InteractionTypeResultPicked, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypeScrolledToEndOfPage, writeOnlyEventRetention},
	{eventcore.InteractionTypeResultTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailSettled, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailLeft, writeOnlyEventRetention},
	{eventcore.InteractionTypeAddTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeRowShowsAdded, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackCreatedResponse, writeOnlyEventRetention},
	{eventcore.InteractionTypeLibraryOpened, writeOnlyEventRetention},
	{eventcore.InteractionTypeLibraryFirstPageShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeListEndNear, writeOnlyEventRetention},
	{eventcore.InteractionTypeNextPageShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackRowShown, writeOnlyEventRetention},
	{eventcore.InteractionTypePlaylistChangeRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypePlaylistChangeFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSelectionActionConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSelectionActionFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackSaveRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackPlayable, writeOnlyEventRetention},
	{eventcore.InteractionTypeAcquireFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeRetryTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeDownloadBarShowsTrackName, writeOnlyEventRetention},
	{eventcore.InteractionTypeServerStateChanged, writeOnlyEventRetention},
	{eventcore.InteractionTypeStatusShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeClearHistoryConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeHistoryClearFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchHistoryRead, writeOnlyEventRetention},
	{eventcore.InteractionTypeBackfillTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeBackfillFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveDownloadsConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveResultShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSigninSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionEstablished, writeOnlyEventRetention},
	{eventcore.InteractionTypeOauthStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeOauthReturned, writeOnlyEventRetention},
	{eventcore.InteractionTypeOauthFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignupSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignupResult, writeOnlyEventRetention},
	{eventcore.InteractionTypeMailRequestSent, writeOnlyEventRetention},
	{eventcore.InteractionTypeMailHandoffReported, writeOnlyEventRetention},
	{eventcore.InteractionTypeRecoverSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeCheckEmailNoticeShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeAuthLinkOpened, writeOnlyEventRetention},
	{eventcore.InteractionTypeLinkOutcomeShown, writeOnlyEventRetention},
	{eventcore.InteractionTypePasswordSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypePasswordUpdated, writeOnlyEventRetention},
	{eventcore.InteractionTypeOthersRevokeFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppOpened, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionResolved, writeOnlyEventRetention},
	{eventcore.InteractionTypeRefreshStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeRefreshDone, writeOnlyEventRetention},
	{eventcore.InteractionTypeRefreshFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionState, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignoutConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignedOutScreenShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignoutFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeProcessStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppUsable, writeOnlyEventRetention},
	{eventcore.InteractionTypeFirstFrame, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppForegrounded, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppBackgrounded, writeOnlyEventRetention},
	{eventcore.InteractionTypeNavTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeScreenContentVisible, writeOnlyEventRetention},
	{eventcore.InteractionTypePageHidden, writeOnlyEventRetention},
	{eventcore.InteractionTypeForegroundHourCounted, writeOnlyEventRetention},
	{eventcore.InteractionTypeAnimationSampled, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypeUserDayEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypePlayRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeAudioAudible, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackLeft, writeOnlyEventRetention},
	{eventcore.InteractionTypeQueueRestored, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveReady, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveStateShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeStorageShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSavedListShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSavedVerified, writeOnlyEventRetention},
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
