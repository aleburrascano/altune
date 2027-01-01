package event_test

import (
	eventcore "altune/api/search/internal/core/event"
	"encoding/json"
	"os"
	"testing"
)

type catalogEvent struct {
	Name    string            `json:"name"`
	Status  string            `json:"status"`
	Senders map[string]string `json:"senders"`
	Aliases []string          `json:"aliases"`
}

type catalogFile struct {
	Events []catalogEvent `json:"events"`
}

func readCatalog(t *testing.T) catalogFile {
	t.Helper()
	raw, err := os.ReadFile("../../../../../../spec/events/catalog.json")
	if err != nil {
		t.Fatalf("read the event catalog: %v", err)
	}
	var catalog catalogFile
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatalf("parse the event catalog: %v", err)
	}
	return catalog
}

func (e catalogEvent) sentByClient() bool {
	if e.Status == "legacy" {
		return true
	}
	for sender := range e.Senders {
		if sender != "server" {
			return true
		}
	}
	return false
}

func checkNotSubmittable(t *testing.T, name string, got eventcore.InteractionType) {
	t.Helper()
	if got.ClientSubmittable() {
		t.Errorf("catalog event %q has no sender, yet it is a client-submittable interaction type", name)
	}
}

func TestCatalogEvents_AreAcceptedAsTheCatalogDeclares(t *testing.T) {
	catalog := readCatalog(t)
	if len(catalog.Events) == 0 {
		t.Fatal("the event catalog lists no event")
	}
	for _, event := range catalog.Events {
		got := eventcore.ParseInteractionType(event.Name)
		if !event.sentByClient() {
			checkNotSubmittable(t, event.Name, got)
			continue
		}
		if got == eventcore.InteractionTypeUnknown || !got.ClientSubmittable() {
			t.Errorf("catalog event %q is not a client-submittable interaction type", event.Name)
		}
		for _, alias := range event.Aliases {
			if eventcore.ParseInteractionType(alias) != got {
				t.Errorf("catalog alias %q does not resolve to %q", alias, event.Name)
			}
		}
	}
}

func TestClientSubmittableTypeNames_AreExactlyTheCatalogEventsSomeoneSends(t *testing.T) {
	catalog := readCatalog(t)
	want := map[string]bool{}
	for _, event := range catalog.Events {
		if event.sentByClient() {
			want[event.Name] = true
		}
	}
	got := eventcore.ClientSubmittableTypeNames()
	if len(got) != len(want) {
		t.Fatalf("ClientSubmittableTypeNames() has %d names, the catalog lists %d events with a sender or a legacy status", len(got), len(want))
	}
	for _, name := range got {
		if !want[name] {
			t.Errorf("ClientSubmittableTypeNames() holds %q, which no catalog sender sends", name)
		}
	}
}

func TestInteractionType_String(t *testing.T) {
	tests := []struct {
		et   eventcore.InteractionType
		want string
	}{
		{eventcore.InteractionTypeSearchPerformed, "search_performed"},
		{eventcore.InteractionTypeResultsShown, "results_shown"},
		{eventcore.InteractionTypeResultClicked, "result_clicked"},
		{eventcore.InteractionTypePlay, "play"},
		{eventcore.InteractionTypeSkip, "skip"},
		{eventcore.InteractionTypeCompleted, "completed"},
		{eventcore.InteractionTypeLibraryAdd, "library_add"},
		{eventcore.InteractionTypeWrongAlbum, "wrong_album"},
		{eventcore.InteractionTypeSearchFailed, "search_failed"},
		{eventcore.InteractionTypeSearchDegraded, "search_degraded"},
		{eventcore.InteractionTypePlaybackHealth, "playback_health"},
		{eventcore.InteractionTypeDetailHealth, "search_detail_health"},
		{eventcore.InteractionTypeAcquisitionUi, "download_ui"},
		{eventcore.InteractionTypeClientError, "client_error"},
		{eventcore.InteractionTypeDiscographyObserved, "discography_observed"},
		{eventcore.InteractionTypeUnknown, "unknown"},
		{eventcore.InteractionType(999), "unknown"},
		{eventcore.InteractionTypeUserAction, "user_action"},
		{eventcore.InteractionTypeFailureShown, "failure_shown"},
		{eventcore.InteractionTypeSseReconnect, "sse_reconnect"},
		{eventcore.InteractionTypeOutboxFlushFailed, "outbox_flush_failed"},
		{eventcore.InteractionTypeDownloadFailed, "download_failed"},
		{eventcore.InteractionTypeAuthFailed, "auth_failed"},
		{eventcore.InteractionTypeActionPerformed, "action_performed"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.et.String()
			if got != tt.want {
				t.Errorf("InteractionType(%d).String() = %q, want %q", tt.et, got, tt.want)
			}
		})
	}
}

func TestPayloadKeysStayPinned(t *testing.T) {
	tests := []struct {
		key  string
		want string
	}{
		{eventcore.PayloadKeyZeroResult, "zero_result"},
		{eventcore.PayloadKeyTailNoiseTop5, "tail_noise_top5"},
		{eventcore.PayloadKeyResultSignature, "result_signature"},
		{eventcore.PayloadKeySessionId, "session_id"},
		{eventcore.PayloadKeyShownSignatures, "shown_signatures"},
		{eventcore.PayloadKeyDwellMs, "dwell_ms"},
		{eventcore.PayloadKeyArtistRef, "artist_ref"},
		{eventcore.PayloadKeyReleases, "releases"},
		{eventcore.PayloadKeySingleProvider, "single_provider"},
		{eventcore.PayloadKeySingleProviderNoId, "single_provider_no_id"},
		{eventcore.PayloadKeyProviderCounts, "provider_counts"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if tt.key != tt.want {
				t.Errorf("payload key = %q, want %q", tt.key, tt.want)
			}
		})
	}
}

func TestParseInteractionType(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  eventcore.InteractionType
	}{
		{name: "search_performed", input: "search_performed", want: eventcore.InteractionTypeSearchPerformed},
		{name: "results_shown", input: "results_shown", want: eventcore.InteractionTypeResultsShown},
		{name: "result_clicked", input: "result_clicked", want: eventcore.InteractionTypeResultClicked},
		{name: "play", input: "play", want: eventcore.InteractionTypePlay},
		{name: "skip", input: "skip", want: eventcore.InteractionTypeSkip},
		{name: "completed", input: "completed", want: eventcore.InteractionTypeCompleted},
		{name: "library_add", input: "library_add", want: eventcore.InteractionTypeLibraryAdd},
		{name: "wrong_album", input: "wrong_album", want: eventcore.InteractionTypeWrongAlbum},
		{name: "search_failed", input: "search_failed", want: eventcore.InteractionTypeSearchFailed},
		{name: "search_degraded", input: "search_degraded", want: eventcore.InteractionTypeSearchDegraded},
		{name: "playback_health", input: "playback_health", want: eventcore.InteractionTypePlaybackHealth},
		{name: "detail_health", input: "detail_health", want: eventcore.InteractionTypeDetailHealth},
		{name: "acquisition_ui", input: "acquisition_ui", want: eventcore.InteractionTypeAcquisitionUi},
		{name: "search_detail_health", input: "search_detail_health", want: eventcore.InteractionTypeDetailHealth},
		{name: "download_ui", input: "download_ui", want: eventcore.InteractionTypeAcquisitionUi},
		{name: "client_error", input: "client_error", want: eventcore.InteractionTypeClientError},
		{name: "user_action", input: "user_action", want: eventcore.InteractionTypeUserAction},
		{name: "failure_shown", input: "failure_shown", want: eventcore.InteractionTypeFailureShown},
		{name: "sse_reconnect", input: "sse_reconnect", want: eventcore.InteractionTypeSseReconnect},
		{name: "outbox_flush_failed", input: "outbox_flush_failed", want: eventcore.InteractionTypeOutboxFlushFailed},
		{name: "download_failed", input: "download_failed", want: eventcore.InteractionTypeDownloadFailed},
		{name: "discography_observed", input: "discography_observed", want: eventcore.InteractionTypeDiscographyObserved},
		{name: "invalid", input: "page_view", want: eventcore.InteractionTypeUnknown},
		{name: "empty", input: "", want: eventcore.InteractionTypeUnknown},
		{name: "uppercase rejected", input: "Play", want: eventcore.InteractionTypeUnknown},
		{name: "sentinel name rejected", input: "unknown", want: eventcore.InteractionTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := eventcore.ParseInteractionType(tt.input)
			if got != tt.want {
				t.Errorf("ParseInteractionType(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseInteractionType_RoundTrip(t *testing.T) {
	types := []eventcore.InteractionType{
		eventcore.InteractionTypeSearchPerformed, eventcore.InteractionTypeResultsShown, eventcore.InteractionTypeResultClicked,
		eventcore.InteractionTypePlay, eventcore.InteractionTypeSkip, eventcore.InteractionTypeCompleted,
		eventcore.InteractionTypeLibraryAdd, eventcore.InteractionTypeWrongAlbum, eventcore.InteractionTypeSearchFailed,
		eventcore.InteractionTypeSearchDegraded, eventcore.InteractionTypePlaybackHealth, eventcore.InteractionTypeDetailHealth,
		eventcore.InteractionTypeAcquisitionUi, eventcore.InteractionTypeClientError,
		eventcore.InteractionTypeUserAction, eventcore.InteractionTypeFailureShown,
		eventcore.InteractionTypeSseReconnect, eventcore.InteractionTypeOutboxFlushFailed, eventcore.InteractionTypeDownloadFailed,
		eventcore.InteractionTypeDiscographyObserved, eventcore.InteractionTypeScreenView, eventcore.InteractionTypePlayStart,
		eventcore.InteractionTypeActionPerformed,
	}
	for _, et := range types {
		t.Run(et.String(), func(t *testing.T) {
			parsed := eventcore.ParseInteractionType(et.String())
			if parsed != et {
				t.Errorf("round-trip: got %v, want %v", parsed, et)
			}
		})
	}
}

func TestInteractionType_ClientSubmittable(t *testing.T) {
	tests := []struct {
		et   eventcore.InteractionType
		want bool
	}{
		{eventcore.InteractionTypeUnknown, false},
		{eventcore.InteractionTypeSearchPerformed, false},
		{eventcore.InteractionTypeResultsShown, true},
		{eventcore.InteractionTypeResultClicked, true},
		{eventcore.InteractionTypePlay, true},
		{eventcore.InteractionTypeSkip, true},
		{eventcore.InteractionTypeCompleted, true},
		{eventcore.InteractionTypeLibraryAdd, true},
		{eventcore.InteractionTypeWrongAlbum, true},
		{eventcore.InteractionTypeSearchFailed, true},
		{eventcore.InteractionTypeSearchDegraded, true},
		{eventcore.InteractionTypePlaybackHealth, true},
		{eventcore.InteractionTypeDetailHealth, true},
		{eventcore.InteractionTypeAcquisitionUi, true},
		{eventcore.InteractionTypeClientError, true},
		{eventcore.InteractionTypeUserAction, true},
		{eventcore.InteractionTypeFailureShown, true},
		{eventcore.InteractionTypeSseReconnect, true},
		{eventcore.InteractionTypeOutboxFlushFailed, true},
		{eventcore.InteractionTypeDownloadFailed, true},
		{eventcore.InteractionTypeActionPerformed, true},
		{eventcore.InteractionTypeDiscographyObserved, false},
		{eventcore.InteractionTypeAuthFailed, false},
		{eventcore.InteractionTypeScreenView, true},
		{eventcore.InteractionTypePlayStart, true},
		{eventcore.InteractionType(999), false},
	}

	for _, tt := range tests {
		t.Run(tt.et.String(), func(t *testing.T) {
			got := tt.et.ClientSubmittable()
			if got != tt.want {
				t.Errorf("InteractionType(%d).ClientSubmittable() = %v, want %v", tt.et, got, tt.want)
			}
		})
	}
}
