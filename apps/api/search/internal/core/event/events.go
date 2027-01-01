package event

import (
	"altune/api/shared/correlation"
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
	InteractionTypeActionPerformed
	InteractionTypeSearchSubmitted
	InteractionTypeSuggestRequested
	InteractionTypeSuggestionsShown
	InteractionTypeSuggestionPicked
	InteractionTypeResultPicked
	InteractionTypeSearchEnded
	InteractionTypeScrolledToEndOfPage
	InteractionTypeResultTapped
	InteractionTypeDetailShown
	InteractionTypeDetailSettled
	InteractionTypeDetailLeft
	InteractionTypeAddTapped
	InteractionTypeRowShowsAdded
	InteractionTypeTrackCreatedResponse
	InteractionTypeLibraryOpened
	InteractionTypeLibraryFirstPageShown
	InteractionTypeListEndNear
	InteractionTypeNextPageShown
	InteractionTypeTrackRowShown
	InteractionTypePlaylistChangeRequested
	InteractionTypePlaylistChangeFinished
	InteractionTypeSelectionActionConfirmed
	InteractionTypeSelectionActionFinished
	InteractionTypeTrackSaveRequested
	InteractionTypeTrackPlayable
	InteractionTypeAcquireFinished
	InteractionTypeRetryTapped
	InteractionTypeDownloadBarShowsTrackName
	InteractionTypeServerStateChanged
	InteractionTypeStatusShown
	InteractionTypeClearHistoryConfirmed
	InteractionTypeHistoryClearFinished
	InteractionTypeSearchHistoryRead
	InteractionTypeBackfillTapped
	InteractionTypeBackfillFinished
	InteractionTypeRemoveDownloadsConfirmed
	InteractionTypeRemoveResultShown
	InteractionTypeSaveRequested
	InteractionTypeRemoveRequested
	InteractionTypeRemoveFinished
	InteractionTypeSigninSubmitted
	InteractionTypeSessionEstablished
	InteractionTypeOauthStarted
	InteractionTypeOauthReturned
	InteractionTypeOauthFinished
	InteractionTypeSignupSubmitted
	InteractionTypeSignupResult
	InteractionTypeMailRequestSent
	InteractionTypeMailHandoffReported
	InteractionTypeRecoverSubmitted
	InteractionTypeCheckEmailNoticeShown
	InteractionTypeAuthLinkOpened
	InteractionTypeLinkOutcomeShown
	InteractionTypePasswordSubmitted
	InteractionTypePasswordUpdated
	InteractionTypeOthersRevokeFinished
	InteractionTypeAppOpened
	InteractionTypeSessionResolved
	InteractionTypeRefreshStarted
	InteractionTypeRefreshDone
	InteractionTypeRefreshFailed
	InteractionTypeSessionState
	InteractionTypeSignoutConfirmed
	InteractionTypeSignedOutScreenShown
	InteractionTypeSignoutFinished
	InteractionTypeProcessStarted
	InteractionTypeAppUsable
	InteractionTypeFirstFrame
	InteractionTypeAppForegrounded
	InteractionTypeAppBackgrounded
	InteractionTypeNavTapped
	InteractionTypeScreenContentVisible
	InteractionTypePageHidden
	InteractionTypeForegroundHourCounted
	InteractionTypeAnimationSampled
	InteractionTypeSessionStarted
	InteractionTypeSessionEnded
	InteractionTypeUserDayEnded
	InteractionTypePlayRequested
	InteractionTypeAudioAudible
	InteractionTypeTrackEnded
	InteractionTypeTrackLeft
	InteractionTypeQueueRestored
	InteractionTypeSaveReady
	InteractionTypeSaveFinished
	InteractionTypeSaveStateShown
	InteractionTypeStorageShown
	InteractionTypeSavedListShown
	InteractionTypeSavedVerified
)

var interactionTypeNames = map[InteractionType]string{
	InteractionTypeSearchPerformed:           "search_performed",
	InteractionTypeResultsShown:              "results_shown",
	InteractionTypeResultClicked:             "result_clicked",
	InteractionTypePlay:                      "play",
	InteractionTypeSkip:                      "skip",
	InteractionTypeCompleted:                 "completed",
	InteractionTypeLibraryAdd:                "library_add",
	InteractionTypeWrongAlbum:                "wrong_album",
	InteractionTypeSearchFailed:              "search_failed",
	InteractionTypeSearchDegraded:            "search_degraded",
	InteractionTypePlaybackHealth:            "playback_health",
	InteractionTypeDetailHealth:              "search_detail_health",
	InteractionTypeAcquisitionUi:             "download_ui",
	InteractionTypeClientError:               "client_error",
	InteractionTypeUserAction:                "user_action",
	InteractionTypeFailureShown:              "failure_shown",
	InteractionTypeDiscographyObserved:       "discography_observed",
	InteractionTypeSseReconnect:              "sse_reconnect",
	InteractionTypeOutboxFlushFailed:         "outbox_flush_failed",
	InteractionTypeDownloadFailed:            "download_failed",
	InteractionTypeAuthFailed:                "auth_failed",
	InteractionTypeScreenView:                "screen_view",
	InteractionTypePlayStart:                 "play_start",
	InteractionTypeActionPerformed:           "action_performed",
	InteractionTypeSearchSubmitted:           "search_submitted",
	InteractionTypeSuggestRequested:          "suggest_requested",
	InteractionTypeSuggestionsShown:          "suggestions_shown",
	InteractionTypeSuggestionPicked:          "suggestion_picked",
	InteractionTypeResultPicked:              "result_picked",
	InteractionTypeSearchEnded:               "search_ended",
	InteractionTypeScrolledToEndOfPage:       "scrolled_to_end_of_page",
	InteractionTypeResultTapped:              "result_tapped",
	InteractionTypeDetailShown:               "detail_shown",
	InteractionTypeDetailSettled:             "detail_settled",
	InteractionTypeDetailLeft:                "detail_left",
	InteractionTypeAddTapped:                 "add_tapped",
	InteractionTypeRowShowsAdded:             "row_shows_added",
	InteractionTypeTrackCreatedResponse:      "track_created_response",
	InteractionTypeLibraryOpened:             "library_opened",
	InteractionTypeLibraryFirstPageShown:     "library_first_page_shown",
	InteractionTypeListEndNear:               "list_end_near",
	InteractionTypeNextPageShown:             "next_page_shown",
	InteractionTypeTrackRowShown:             "track_row_shown",
	InteractionTypePlaylistChangeRequested:   "playlist_change_requested",
	InteractionTypePlaylistChangeFinished:    "playlist_change_finished",
	InteractionTypeSelectionActionConfirmed:  "selection_action_confirmed",
	InteractionTypeSelectionActionFinished:   "selection_action_finished",
	InteractionTypeTrackSaveRequested:        "track_save_requested",
	InteractionTypeTrackPlayable:             "track_playable",
	InteractionTypeAcquireFinished:           "acquire_finished",
	InteractionTypeRetryTapped:               "retry_tapped",
	InteractionTypeDownloadBarShowsTrackName: "download_bar_shows_track_name",
	InteractionTypeServerStateChanged:        "server_state_changed",
	InteractionTypeStatusShown:               "status_shown",
	InteractionTypeClearHistoryConfirmed:     "clear_history_confirmed",
	InteractionTypeHistoryClearFinished:      "history_clear_finished",
	InteractionTypeSearchHistoryRead:         "search_history_read",
	InteractionTypeBackfillTapped:            "backfill_tapped",
	InteractionTypeBackfillFinished:          "backfill_finished",
	InteractionTypeRemoveDownloadsConfirmed:  "remove_downloads_confirmed",
	InteractionTypeRemoveResultShown:         "remove_result_shown",
	InteractionTypeSaveRequested:             "save_requested",
	InteractionTypeRemoveRequested:           "remove_requested",
	InteractionTypeRemoveFinished:            "remove_finished",
	InteractionTypeSigninSubmitted:           "signin_submitted",
	InteractionTypeSessionEstablished:        "session_established",
	InteractionTypeOauthStarted:              "oauth_started",
	InteractionTypeOauthReturned:             "oauth_returned",
	InteractionTypeOauthFinished:             "oauth_finished",
	InteractionTypeSignupSubmitted:           "signup_submitted",
	InteractionTypeSignupResult:              "signup_result",
	InteractionTypeMailRequestSent:           "mail_request_sent",
	InteractionTypeMailHandoffReported:       "mail_handoff_reported",
	InteractionTypeRecoverSubmitted:          "recover_submitted",
	InteractionTypeCheckEmailNoticeShown:     "check_email_notice_shown",
	InteractionTypeAuthLinkOpened:            "auth_link_opened",
	InteractionTypeLinkOutcomeShown:          "link_outcome_shown",
	InteractionTypePasswordSubmitted:         "password_submitted",
	InteractionTypePasswordUpdated:           "password_updated",
	InteractionTypeOthersRevokeFinished:      "others_revoke_finished",
	InteractionTypeAppOpened:                 "app_opened",
	InteractionTypeSessionResolved:           "session_resolved",
	InteractionTypeRefreshStarted:            "refresh_started",
	InteractionTypeRefreshDone:               "refresh_done",
	InteractionTypeRefreshFailed:             "refresh_failed",
	InteractionTypeSessionState:              "session_state",
	InteractionTypeSignoutConfirmed:          "signout_confirmed",
	InteractionTypeSignedOutScreenShown:      "signed_out_screen_shown",
	InteractionTypeSignoutFinished:           "signout_finished",
	InteractionTypeProcessStarted:            "process_started",
	InteractionTypeAppUsable:                 "app_usable",
	InteractionTypeFirstFrame:                "first_frame",
	InteractionTypeAppForegrounded:           "app_foregrounded",
	InteractionTypeAppBackgrounded:           "app_backgrounded",
	InteractionTypeNavTapped:                 "nav_tapped",
	InteractionTypeScreenContentVisible:      "screen_content_visible",
	InteractionTypePageHidden:                "page_hidden",
	InteractionTypeForegroundHourCounted:     "foreground_hour_counted",
	InteractionTypeAnimationSampled:          "animation_sampled",
	InteractionTypeSessionStarted:            "session_started",
	InteractionTypeSessionEnded:              "session_ended",
	InteractionTypeUserDayEnded:              "user_day_ended",
	InteractionTypePlayRequested:             "play_requested",
	InteractionTypeAudioAudible:              "audio_audible",
	InteractionTypeTrackEnded:                "track_ended",
	InteractionTypeTrackLeft:                 "track_left",
	InteractionTypeQueueRestored:             "queue_restored",
	InteractionTypeSaveReady:                 "save_ready",
	InteractionTypeSaveFinished:              "save_finished",
	InteractionTypeSaveStateShown:            "save_state_shown",
	InteractionTypeStorageShown:              "storage_shown",
	InteractionTypeSavedListShown:            "saved_list_shown",
	InteractionTypeSavedVerified:             "saved_verified",
}

func (e InteractionType) String() string {
	if name, ok := interactionTypeNames[e]; ok {
		return name
	}
	return "unknown"
}

func (e InteractionType) ClientSubmittable() bool {
	return clientEventNames[e.String()]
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

func LegacyTypeNames() []string {
	names := make([]string, 0, len(legacyEventNames))
	for name := range legacyEventNames {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func ParseInteractionType(s string) InteractionType {
	if current, ok := legacyEventNames[s]; ok {
		s = current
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
	CorrelationId    correlation.ID
	ClientOccurredAt time.Time
	Platform         string
	AppVersion       string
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

type SearchID string

type EventID string
