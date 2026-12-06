package domain

import (
	"altune/api/shared/ids"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type InteractionType int

const (
	InteractionTypeUnknown InteractionType = iota
	InteractionTypeSearchPerformed
	InteractionTypeResultsShown
	InteractionTypeResultClicked
	InteractionTypePlay
	InteractionTypeSkip
	InteractionTypeCompleted
	InteractionTypeLibraryAdd
	InteractionTypeWrongAlbum
	InteractionTypeSearchFailed
	InteractionTypeSearchDegraded
	InteractionTypePlaybackHealth
	InteractionTypeDiscographyObserved
	InteractionTypeDetailHealth
	InteractionTypeAcquisitionUi
	InteractionTypeClientError
	InteractionTypeUserAction
	InteractionTypeFailureShown
	InteractionTypeSseReconnect
	InteractionTypeOutboxFlushFailed
	InteractionTypeDownloadFailed
	InteractionTypeAuthFailed
	InteractionTypeScreenView
	InteractionTypePlayStart
)

var interactionTypeNames = map[InteractionType]string{
	InteractionTypeSearchPerformed:     "search_performed",
	InteractionTypeResultsShown:        "results_shown",
	InteractionTypeResultClicked:       "result_clicked",
	InteractionTypePlay:                "play",
	InteractionTypeSkip:                "skip",
	InteractionTypeCompleted:           "completed",
	InteractionTypeLibraryAdd:          "library_add",
	InteractionTypeWrongAlbum:          "wrong_album",
	InteractionTypeSearchFailed:        "search_failed",
	InteractionTypeSearchDegraded:      "search_degraded",
	InteractionTypePlaybackHealth:      "playback_health",
	InteractionTypeDetailHealth:        "search_detail_health",
	InteractionTypeAcquisitionUi:       "download_ui",
	InteractionTypeClientError:         "client_error",
	InteractionTypeUserAction:          "user_action",
	InteractionTypeFailureShown:        "failure_shown",
	InteractionTypeDiscographyObserved: "discography_observed",
	InteractionTypeSseReconnect:        "sse_reconnect",
	InteractionTypeOutboxFlushFailed:   "outbox_flush_failed",
	InteractionTypeDownloadFailed:      "download_failed",
	InteractionTypeAuthFailed:          "auth_failed",
	InteractionTypeScreenView:          "screen_view",
	InteractionTypePlayStart:           "play_start",
}

func (e InteractionType) String() string {
	if name, ok := interactionTypeNames[e]; ok {
		return name
	}
	return "unknown"
}

func (e InteractionType) ClientSubmittable() bool {
	switch e {
	case InteractionTypeResultsShown, InteractionTypeResultClicked, InteractionTypePlay, InteractionTypeSkip,
		InteractionTypeCompleted, InteractionTypeLibraryAdd, InteractionTypeWrongAlbum, InteractionTypeSearchFailed,
		InteractionTypeSearchDegraded, InteractionTypePlaybackHealth, InteractionTypeDetailHealth,
		InteractionTypeAcquisitionUi, InteractionTypeClientError, InteractionTypeUserAction, InteractionTypeFailureShown,
		InteractionTypeSseReconnect, InteractionTypeOutboxFlushFailed, InteractionTypeDownloadFailed,
		InteractionTypeScreenView, InteractionTypePlayStart:
		return true
	case InteractionTypeUnknown, InteractionTypeSearchPerformed, InteractionTypeDiscographyObserved, InteractionTypeAuthFailed:
		return false
	}
	return false
}

func ClientSubmittableTypeNames() []string {
	var names []string
	for t, name := range interactionTypeNames {
		if t.ClientSubmittable() {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

var legacyInteractionNames = map[string]InteractionType{
	"detail_health":  InteractionTypeDetailHealth,
	"acquisition_ui": InteractionTypeAcquisitionUi,
}

func LegacyTypeNames() []string {
	names := make([]string, 0, len(legacyInteractionNames))
	for name := range legacyInteractionNames {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func ParseInteractionType(s string) InteractionType {
	if t, ok := legacyInteractionNames[s]; ok {
		return t
	}
	for t, name := range interactionTypeNames {
		if name == s {
			return t
		}
	}
	return InteractionTypeUnknown
}

const (
	PayloadKeyZeroResult         = "zero_result"
	PayloadKeyTailNoiseTop5      = "tail_noise_top5"
	PayloadKeyResultSignature    = "result_signature"
	PayloadKeySessionId          = "session_id"
	PayloadKeyShownSignatures    = "shown_signatures"
	PayloadKeyDwellMs            = "dwell_ms"
	PayloadKeyArtistRef          = "artist_ref"
	PayloadKeyReleases           = "releases"
	PayloadKeySingleProvider     = "single_provider"
	PayloadKeySingleProviderNoId = "single_provider_no_id"
	PayloadKeyProviderCounts     = "provider_counts"
)

type InteractionEvent struct {
	OccurredAt       time.Time
	UserId           ids.UserId
	Type             InteractionType
	QueryNorm        string
	SearchId         SearchID
	EventId          EventID
	CorrelationId    CorrelationID
	ClientOccurredAt time.Time
	Payload          EventPayload
}

type EventPayload map[string]json.RawMessage

type PayloadField struct {
	key string
	raw json.RawMessage
	err error
}

func Field[T any](key string, value T) PayloadField {
	raw, err := json.Marshal(value)
	return PayloadField{key: key, raw: raw, err: err}
}

func NewEventPayload(fields ...PayloadField) (EventPayload, error) {
	payload := make(EventPayload, len(fields))
	for _, f := range fields {
		if f.err != nil {
			return nil, fmt.Errorf("encode event payload field %q: %w", f.key, f.err)
		}
		payload[f.key] = f.raw
	}
	return payload, nil
}
