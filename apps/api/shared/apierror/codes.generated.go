package apierror

import "strconv"

type Kind int

const (
	KindInternal Kind = iota
	KindInvalid
	KindUnauthenticated
	KindForbidden
	KindNotFound
	KindConflict
	KindTooLarge
	KindRateLimited
	KindUpstreamFailed
	KindUnavailable
	KindTimeout
	KindUnprocessable
)

var kindNames = map[Kind]string{
	KindInternal:        "internal",
	KindInvalid:         "invalid",
	KindUnauthenticated: "unauthenticated",
	KindForbidden:       "forbidden",
	KindNotFound:        "not_found",
	KindConflict:        "conflict",
	KindTooLarge:        "too_large",
	KindRateLimited:     "rate_limited",
	KindUpstreamFailed:  "upstream_failed",
	KindUnavailable:     "unavailable",
	KindTimeout:         "timeout",
	KindUnprocessable:   "unprocessable",
}

func (k Kind) String() string {
	if name, ok := kindNames[k]; ok {
		return name
	}
	return "kind(" + strconv.Itoa(int(k)) + ")"
}

var (
	CodeInternal                         = Code{name: "internal", kind: KindInternal, title: "Internal server error"}
	CodeRequestInvalidID                 = Code{name: "request.invalid_id", kind: KindInvalid, title: "Invalid identifier"}
	CodeRequestInvalid                   = Code{name: "request.invalid_body", kind: KindInvalid, title: "Invalid request body"}
	CodeRequestTooLarge                  = Code{name: "request.too_large", kind: KindTooLarge, title: "Request body too large"}
	CodeRequestTimeout                   = Code{name: "request.timeout", kind: KindTimeout, title: "Request timed out"}
	CodeServiceUnavailable               = Code{name: "service.unavailable", kind: KindUnavailable, title: "Service temporarily unavailable"}
	CodeAuthThrottled                    = Code{name: "auth.throttled", kind: KindRateLimited, title: "Too many failed authentication attempts"}
	CodeAuthUnavailable                  = Code{name: "auth.unavailable", kind: KindUnavailable, title: "Authentication unavailable"}
	CodeAuthTokenInvalid                 = Code{name: "auth.token_invalid", kind: KindUnauthenticated, title: "Invalid token"}
	CodeAuthTokenMissing                 = Code{name: "auth.token_missing", kind: KindUnauthenticated, title: "Authentication required"}
	CodeAuthTokenMalformed               = Code{name: "auth.token_malformed", kind: KindUnauthenticated, title: "Malformed authorization header"}
	CodeAuthTokenSignatureInvalid        = Code{name: "auth.token_signature_invalid", kind: KindUnauthenticated, title: "Invalid token signature"}
	CodeAuthTokenExpired                 = Code{name: "auth.token_expired", kind: KindUnauthenticated, title: "Token expired"}
	CodeAuthTokenRevoked                 = Code{name: "auth.token_revoked", kind: KindUnauthenticated, title: "Token revoked"}
	CodeAuthTokenClaimMissingEXP         = Code{name: "auth.token_claim_missing_exp", kind: KindUnauthenticated, title: "Token has no expiry"}
	CodeAuthTokenClaimInvalidISS         = Code{name: "auth.token_claim_invalid_iss", kind: KindUnauthenticated, title: "Token issuer is not accepted"}
	CodeAuthTokenClaimInvalidAUD         = Code{name: "auth.token_claim_invalid_aud", kind: KindUnauthenticated, title: "Token audience is not accepted"}
	CodeAuthTokenClaimInvalidSUB         = Code{name: "auth.token_claim_invalid_sub", kind: KindUnauthenticated, title: "Token subject is invalid"}
	CodeAuthTokenClaimInvalidIAT         = Code{name: "auth.token_claim_invalid_iat", kind: KindUnauthenticated, title: "Token issue time is invalid"}
	CodeAuthFailureInvalidBody           = Code{name: "auth_failure.invalid_body", kind: KindInvalid, title: "Invalid auth failure report"}
	CodeEventStreamUnsupported           = Code{name: "eventstream.streaming_unsupported", kind: KindInternal, title: "Streaming unsupported"}
	CodeEventStreamTooManyStreams        = Code{name: "eventstream.too_many_streams", kind: KindRateLimited, title: "Too many event streams"}
	CodeObservePrincipalRequired         = Code{name: "observe.principal_required", kind: KindForbidden, title: "Overseer principal required"}
	CodeObserveInvalidGroupBy            = Code{name: "observe.invalid_group_by", kind: KindInvalid, title: "Invalid discography grouping"}
	CodeObserveInvalidWindowDays         = Code{name: "observe.invalid_window_days", kind: KindInvalid, title: "Invalid window_days"}
	CodeObserveQualityTimeout            = Code{name: "observe.discography_quality_timeout", kind: KindTimeout, title: "Discography quality query timed out"}
	CodeObserveEventFeedDown             = Code{name: "observe.event_feed_unavailable", kind: KindUnavailable, title: "Event feed unavailable"}
	CodeObserveStreamLimit               = Code{name: "observe.stream_subscriber_limit", kind: KindRateLimited, title: "Too many observe streams open"}
	CodeObserveStreamingUnsupported      = Code{name: "observe.streaming_unsupported", kind: KindInternal, title: "Streaming unsupported"}
	CodeObserveStreamUnavailable         = Code{name: "observe.stream_unavailable", kind: KindUnavailable, title: "Stream unavailable"}
	CodeCatalogTrackNotFound             = Code{name: "catalog.track_not_found", successor: "library.track_not_found", kind: KindNotFound, title: "Track not found"}
	CodeCatalogPlaylistNotFound          = Code{name: "catalog.playlist_not_found", successor: "library.playlist_not_found", kind: KindNotFound, title: "Playlist not found"}
	CodeCatalogAudioNotAvailable         = Code{name: "catalog.audio_not_available", successor: "library.audio_not_available", kind: KindNotFound, title: "Audio not available"}
	CodeCatalogAudioTemporarilyDown      = Code{name: "catalog.audio_temporarily_unavailable", successor: "library.audio_temporarily_unavailable", kind: KindUnavailable, title: "Audio temporarily unavailable"}
	CodeCatalogTemporarilyDown           = Code{name: "catalog.temporarily_unavailable", successor: "library.temporarily_unavailable", kind: KindUnavailable, title: "Catalog temporarily unavailable"}
	CodeCatalogAudioOrphaned             = Code{name: "catalog.audio_orphaned", successor: "library.audio_orphaned", kind: KindInternal, title: "Track deleted but audio file orphaned"}
	CodeCatalogTrackAlreadyInPlaylist    = Code{name: "catalog.track_already_in_playlist", successor: "library.track_already_in_playlist", kind: KindConflict, title: "Track already in playlist"}
	CodeCatalogTrackIDsRequired          = Code{name: "catalog.track_ids_required", successor: "library.track_ids_required", kind: KindInvalid, title: "Track ids required"}
	CodeCatalogBatchTooLarge             = Code{name: "catalog.batch_too_large", successor: "library.batch_too_large", kind: KindInvalid, title: "Too many track ids"}
	CodeCatalogInvalidTrackID            = Code{name: "catalog.invalid_track_id", successor: "library.invalid_track_id", kind: KindInvalid, title: "Invalid track id"}
	CodeCatalogFeaturedArtistKeyRequired = Code{name: "catalog.featured_artist_key_required", successor: "library.featured_artist_key_required", kind: KindInvalid, title: "Featured artist key required"}
	CodeCatalogInvalidDeezerID           = Code{name: "catalog.invalid_deezer_id", successor: "library.invalid_deezer_id", kind: KindInvalid, title: "Invalid Deezer id"}
	CodeCatalogPlaylistFull              = Code{name: "catalog.playlist_full", successor: "library.playlist_full", kind: KindInvalid, title: "Playlist is full"}
	CodeCatalogTooManyPlaylists          = Code{name: "catalog.too_many_playlists", successor: "library.too_many_playlists", kind: KindInvalid, title: "Playlist limit reached"}
	CodeCatalogLibraryFull               = Code{name: "catalog.library_full", successor: "library.library_full", kind: KindInvalid, title: "Library is full"}
	CodeCatalogBackfillCoolingDown       = Code{name: "catalog.backfill_cooling_down", successor: "library.backfill_cooling_down", kind: KindRateLimited, title: "Featured artist backfill ran recently"}
	CodeCatalogBackfillInProgress        = Code{name: "catalog.backfill_in_progress", successor: "library.backfill_in_progress", kind: KindConflict, title: "Featured artist backfill already in progress"}
	CodeCatalogAudioRateLimited          = Code{name: "catalog.audio_rate_limited", successor: "library.audio_rate_limited", kind: KindRateLimited, title: "Too many audio requests"}
	CodeCatalogWriteRateLimited          = Code{name: "catalog.write_rate_limited", successor: "library.write_rate_limited", kind: KindRateLimited, title: "Too many writes"}
	CodeCatalogValidation                = Code{name: "catalog.validation_error", successor: "library.validation_error", kind: KindInvalid, title: "Invalid catalog input"}
	CodeDiscoveryRateLimited             = Code{name: "discovery.rate_limited", successor: "search.rate_limited", kind: KindRateLimited, title: "Too many requests"}
	CodeDiscoveryInvalidFavorite         = Code{name: "discovery.invalid_favorite", successor: "search.invalid_favorite", kind: KindInvalid, title: "Invalid favorite"}
	CodeDiscoveryFavoritesFull           = Code{name: "discovery.favorites_full", successor: "search.favorites_full", kind: KindConflict, title: "Favorites are full"}
	CodeDiscoveryInvalidEvent            = Code{name: "discovery.invalid_event", successor: "search.invalid_event", kind: KindInvalid, title: "Invalid search event"}
	CodeDiscoveryInvalidBody             = Code{name: "discovery.invalid_body", successor: "search.invalid_body", kind: KindInvalid, title: "Invalid request body"}
	CodeDiscoveryInvalidEventType        = Code{name: "discovery.invalid_event_type", successor: "search.invalid_event_type", kind: KindInvalid, title: "Invalid event type"}
	CodeDiscoveryInvalidKind             = Code{name: "discovery.invalid_kind", successor: "search.invalid_kind", kind: KindInvalid, title: "Invalid kind"}
	CodeDiscoveryInvalidParam            = Code{name: "discovery.invalid_param", successor: "search.invalid_param", kind: KindInvalid, title: "Invalid parameter"}
	CodeDiscoveryInvalidProvider         = Code{name: "discovery.invalid_provider", successor: "search.invalid_provider", kind: KindInvalid, title: "Unknown provider"}
	CodeDiscoveryQueryRequired           = Code{name: "discovery.q_required", successor: "search.q_required", kind: KindInvalid, title: "Query required"}
	CodeDiscoveryAllProvidersFailed      = Code{name: "discovery.all_providers_failed", successor: "search.all_providers_failed", kind: KindUnavailable, title: "Every search provider failed"}
	CodeDiscoveryContentUnserved         = Code{name: "discovery.content_unserved", successor: "search.content_unserved", kind: KindNotFound, title: "Content not served"}
	CodeDiscoveryProviderTimeout         = Code{name: "discovery.provider_timeout", successor: "search.provider_timeout", kind: KindTimeout, title: "Provider timed out"}
	CodeDiscoveryProviderRateLimited     = Code{name: "discovery.provider_rate_limited", successor: "search.provider_rate_limited", kind: KindUnavailable, title: "Provider rate limited"}
	CodeDiscoveryProviderCircuitOpen     = Code{name: "discovery.provider_circuit_open", successor: "search.provider_circuit_open", kind: KindUnavailable, title: "Provider paused after repeated failures"}
	CodeEnrichmentUnavailable            = Code{name: "enrichment_unavailable", kind: KindUnavailable, title: "Enrichment is not configured"}
	CodeDiscoveryProviderError           = Code{name: "discovery.provider_error", successor: "search.provider_error", kind: KindUpstreamFailed, title: "Provider failed"}
	CodePlaybackRateLimited              = Code{name: "playback.rate_limited", kind: KindRateLimited, title: "Too many queue state requests"}
	CodePlaybackUnavailable              = Code{name: "playback.unavailable", kind: KindUnavailable, title: "Queue state temporarily unavailable"}
	CodePlaybackStaleQueueWrite          = Code{name: "playback.stale_queue_write", kind: KindConflict, title: "A newer queue snapshot is already stored"}
	CodePlaybackQueuePositionMismatch    = Code{name: "playback.queue_position_mismatch", kind: KindConflict, title: "Queue position does not match the stored queue"}
	CodePlaybackPositionMsNegative       = Code{name: "playback.position_ms_negative", kind: KindInvalid, title: "Position must not be negative"}
	CodePlaybackQueueTooLong             = Code{name: "playback.queue_too_long", kind: KindInvalid, title: "Queue too long"}
	CodePlaybackStringTooLong            = Code{name: "playback.string_too_long", kind: KindInvalid, title: "Text too long"}
	CodePlaybackStringContainsNul        = Code{name: "playback.string_contains_nul", kind: KindInvalid, title: "Text contains a NUL byte"}
	CodePlaybackCurrentIdxOutOfRange     = Code{name: "playback.current_idx_out_of_range", kind: KindInvalid, title: "Current index out of range"}
	CodePlaybackCurrentTrackIDMissing    = Code{name: "playback.current_track_id_missing", kind: KindInvalid, title: "Current track id missing"}
	CodePlaybackUnknownRepeatMode        = Code{name: "playback.unknown_repeat_mode", kind: KindInvalid, title: "Unknown repeat mode"}
	CodePlaybackUnknownSourceKind        = Code{name: "playback.unknown_source_kind", kind: KindInvalid, title: "Unknown source kind"}
	CodePlaybackUnrecognizedSourceID     = Code{name: "playback.unrecognized_source_id", kind: KindInvalid, title: "Unrecognized source id"}
	CodePlaybackMalformedTrackID         = Code{name: "playback.malformed_track_id", kind: KindInvalid, title: "Malformed track id"}
	CodePlaybackNaturalOrderMismatch     = Code{name: "playback.natural_order_mismatch", kind: KindInvalid, title: "Natural order does not match the queue"}
	CodePlaybackInvalidLyricsQuery       = Code{name: "playback.invalid_lyrics_query", kind: KindInvalid, title: "Invalid lyrics query"}
	CodePlaybackLyricsRateLimited        = Code{name: "playback.lyrics_rate_limited", kind: KindRateLimited, title: "Too many lyrics requests"}
	CodeAcquisitionRetryNotFailed        = Code{name: "acquisition.retry_not_failed", successor: "download.retry_not_failed", kind: KindConflict, title: "Track is not in failed state"}
	CodeAcquisitionCooldownActive        = Code{name: "acquisition.cooldown_active", successor: "download.cooldown_active", kind: KindRateLimited, title: "Cooldown active"}
	CodeAcquisitionReacquireNotReady     = Code{name: "acquisition.reacquire_not_ready", successor: "download.reacquire_not_ready", kind: KindConflict, title: "Track has no audio to replace"}
	CodeAcquisitionJobInFlight           = Code{name: "acquisition.job_in_flight", successor: "download.job_in_flight", kind: KindConflict, title: "Another acquisition for this track is already running"}
	CodeAcquisitionShuttingDown          = Code{name: "acquisition.shutting_down", successor: "download.shutting_down", kind: KindUnavailable, title: "Acquisition is shutting down"}
	CodeAcquisitionPaused                = Code{name: "acquisition.paused", successor: "download.paused", kind: KindUnavailable, title: "Acquisition is paused"}
	CodeAcquisitionRateLimited           = Code{name: "acquisition.rate_limited", successor: "download.rate_limited", kind: KindRateLimited, title: "Too many download requests"}
)

func Catalog() []Code {
	return []Code{
		CodeInternal,
		CodeRequestInvalidID,
		CodeRequestInvalid,
		CodeRequestTooLarge,
		CodeRequestTimeout,
		CodeServiceUnavailable,
		CodeAuthThrottled,
		CodeAuthUnavailable,
		CodeAuthTokenInvalid,
		CodeAuthTokenMissing,
		CodeAuthTokenMalformed,
		CodeAuthTokenSignatureInvalid,
		CodeAuthTokenExpired,
		CodeAuthTokenRevoked,
		CodeAuthTokenClaimMissingEXP,
		CodeAuthTokenClaimInvalidISS,
		CodeAuthTokenClaimInvalidAUD,
		CodeAuthTokenClaimInvalidSUB,
		CodeAuthTokenClaimInvalidIAT,
		CodeAuthFailureInvalidBody,
		CodeEventStreamUnsupported,
		CodeEventStreamTooManyStreams,
		CodeObservePrincipalRequired,
		CodeObserveInvalidGroupBy,
		CodeObserveInvalidWindowDays,
		CodeObserveQualityTimeout,
		CodeObserveEventFeedDown,
		CodeObserveStreamLimit,
		CodeObserveStreamingUnsupported,
		CodeObserveStreamUnavailable,
		CodeCatalogTrackNotFound,
		CodeCatalogPlaylistNotFound,
		CodeCatalogAudioNotAvailable,
		CodeCatalogAudioTemporarilyDown,
		CodeCatalogTemporarilyDown,
		CodeCatalogAudioOrphaned,
		CodeCatalogTrackAlreadyInPlaylist,
		CodeCatalogTrackIDsRequired,
		CodeCatalogBatchTooLarge,
		CodeCatalogInvalidTrackID,
		CodeCatalogFeaturedArtistKeyRequired,
		CodeCatalogInvalidDeezerID,
		CodeCatalogPlaylistFull,
		CodeCatalogTooManyPlaylists,
		CodeCatalogLibraryFull,
		CodeCatalogBackfillCoolingDown,
		CodeCatalogBackfillInProgress,
		CodeCatalogAudioRateLimited,
		CodeCatalogWriteRateLimited,
		CodeCatalogValidation,
		CodeDiscoveryRateLimited,
		CodeDiscoveryInvalidFavorite,
		CodeDiscoveryFavoritesFull,
		CodeDiscoveryInvalidEvent,
		CodeDiscoveryInvalidBody,
		CodeDiscoveryInvalidEventType,
		CodeDiscoveryInvalidKind,
		CodeDiscoveryInvalidParam,
		CodeDiscoveryInvalidProvider,
		CodeDiscoveryQueryRequired,
		CodeDiscoveryAllProvidersFailed,
		CodeDiscoveryContentUnserved,
		CodeDiscoveryProviderTimeout,
		CodeDiscoveryProviderRateLimited,
		CodeDiscoveryProviderCircuitOpen,
		CodeEnrichmentUnavailable,
		CodeDiscoveryProviderError,
		CodePlaybackRateLimited,
		CodePlaybackUnavailable,
		CodePlaybackStaleQueueWrite,
		CodePlaybackQueuePositionMismatch,
		CodePlaybackPositionMsNegative,
		CodePlaybackQueueTooLong,
		CodePlaybackStringTooLong,
		CodePlaybackStringContainsNul,
		CodePlaybackCurrentIdxOutOfRange,
		CodePlaybackCurrentTrackIDMissing,
		CodePlaybackUnknownRepeatMode,
		CodePlaybackUnknownSourceKind,
		CodePlaybackUnrecognizedSourceID,
		CodePlaybackMalformedTrackID,
		CodePlaybackNaturalOrderMismatch,
		CodePlaybackInvalidLyricsQuery,
		CodePlaybackLyricsRateLimited,
		CodeAcquisitionRetryNotFailed,
		CodeAcquisitionCooldownActive,
		CodeAcquisitionReacquireNotReady,
		CodeAcquisitionJobInFlight,
		CodeAcquisitionShuttingDown,
		CodeAcquisitionPaused,
		CodeAcquisitionRateLimited,
	}
}
