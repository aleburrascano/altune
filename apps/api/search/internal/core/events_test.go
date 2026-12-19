package core_test

import (
	"altune/api/search/internal/core"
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
	raw, err := os.ReadFile("../../../../../spec/events/catalog.json")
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

func checkNotSubmittable(t *testing.T, name string, got core.InteractionType) {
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
		got := core.ParseInteractionType(event.Name)
		if !event.sentByClient() {
			checkNotSubmittable(t, event.Name, got)
			continue
		}
		if got == core.InteractionTypeUnknown || !got.ClientSubmittable() {
			t.Errorf("catalog event %q is not a client-submittable interaction type", event.Name)
		}
		for _, alias := range event.Aliases {
			if core.ParseInteractionType(alias) != got {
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
	got := core.ClientSubmittableTypeNames()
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
		et   core.InteractionType
		want string
	}{
		{core.InteractionTypeSearchPerformed, "search_performed"},
		{core.InteractionTypeResultsShown, "results_shown"},
		{core.InteractionTypeResultClicked, "result_clicked"},
		{core.InteractionTypePlay, "play"},
		{core.InteractionTypeSkip, "skip"},
		{core.InteractionTypeCompleted, "completed"},
		{core.InteractionTypeLibraryAdd, "library_add"},
		{core.InteractionTypeWrongAlbum, "wrong_album"},
		{core.InteractionTypeSearchFailed, "search_failed"},
		{core.InteractionTypeSearchDegraded, "search_degraded"},
		{core.InteractionTypePlaybackHealth, "playback_health"},
		{core.InteractionTypeDetailHealth, "search_detail_health"},
		{core.InteractionTypeAcquisitionUi, "download_ui"},
		{core.InteractionTypeClientError, "client_error"},
		{core.InteractionTypeDiscographyObserved, "discography_observed"},
		{core.InteractionTypeUnknown, "unknown"},
		{core.InteractionType(999), "unknown"},
		{core.InteractionTypeUserAction, "user_action"},
		{core.InteractionTypeFailureShown, "failure_shown"},
		{core.InteractionTypeSseReconnect, "sse_reconnect"},
		{core.InteractionTypeOutboxFlushFailed, "outbox_flush_failed"},
		{core.InteractionTypeDownloadFailed, "download_failed"},
		{core.InteractionTypeAuthFailed, "auth_failed"},
		{core.InteractionTypeActionPerformed, "action_performed"},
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
		{core.PayloadKeyZeroResult, "zero_result"},
		{core.PayloadKeyTailNoiseTop5, "tail_noise_top5"},
		{core.PayloadKeyResultSignature, "result_signature"},
		{core.PayloadKeySessionId, "session_id"},
		{core.PayloadKeyShownSignatures, "shown_signatures"},
		{core.PayloadKeyDwellMs, "dwell_ms"},
		{core.PayloadKeyArtistRef, "artist_ref"},
		{core.PayloadKeyReleases, "releases"},
		{core.PayloadKeySingleProvider, "single_provider"},
		{core.PayloadKeySingleProviderNoId, "single_provider_no_id"},
		{core.PayloadKeyProviderCounts, "provider_counts"},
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
		want  core.InteractionType
	}{
		{name: "search_performed", input: "search_performed", want: core.InteractionTypeSearchPerformed},
		{name: "results_shown", input: "results_shown", want: core.InteractionTypeResultsShown},
		{name: "result_clicked", input: "result_clicked", want: core.InteractionTypeResultClicked},
		{name: "play", input: "play", want: core.InteractionTypePlay},
		{name: "skip", input: "skip", want: core.InteractionTypeSkip},
		{name: "completed", input: "completed", want: core.InteractionTypeCompleted},
		{name: "library_add", input: "library_add", want: core.InteractionTypeLibraryAdd},
		{name: "wrong_album", input: "wrong_album", want: core.InteractionTypeWrongAlbum},
		{name: "search_failed", input: "search_failed", want: core.InteractionTypeSearchFailed},
		{name: "search_degraded", input: "search_degraded", want: core.InteractionTypeSearchDegraded},
		{name: "playback_health", input: "playback_health", want: core.InteractionTypePlaybackHealth},
		{name: "detail_health", input: "detail_health", want: core.InteractionTypeDetailHealth},
		{name: "acquisition_ui", input: "acquisition_ui", want: core.InteractionTypeAcquisitionUi},
		{name: "search_detail_health", input: "search_detail_health", want: core.InteractionTypeDetailHealth},
		{name: "download_ui", input: "download_ui", want: core.InteractionTypeAcquisitionUi},
		{name: "client_error", input: "client_error", want: core.InteractionTypeClientError},
		{name: "user_action", input: "user_action", want: core.InteractionTypeUserAction},
		{name: "failure_shown", input: "failure_shown", want: core.InteractionTypeFailureShown},
		{name: "sse_reconnect", input: "sse_reconnect", want: core.InteractionTypeSseReconnect},
		{name: "outbox_flush_failed", input: "outbox_flush_failed", want: core.InteractionTypeOutboxFlushFailed},
		{name: "download_failed", input: "download_failed", want: core.InteractionTypeDownloadFailed},
		{name: "discography_observed", input: "discography_observed", want: core.InteractionTypeDiscographyObserved},
		{name: "invalid", input: "page_view", want: core.InteractionTypeUnknown},
		{name: "empty", input: "", want: core.InteractionTypeUnknown},
		{name: "uppercase rejected", input: "Play", want: core.InteractionTypeUnknown},
		{name: "sentinel name rejected", input: "unknown", want: core.InteractionTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := core.ParseInteractionType(tt.input)
			if got != tt.want {
				t.Errorf("ParseInteractionType(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseInteractionType_RoundTrip(t *testing.T) {
	types := []core.InteractionType{
		core.InteractionTypeSearchPerformed, core.InteractionTypeResultsShown, core.InteractionTypeResultClicked,
		core.InteractionTypePlay, core.InteractionTypeSkip, core.InteractionTypeCompleted,
		core.InteractionTypeLibraryAdd, core.InteractionTypeWrongAlbum, core.InteractionTypeSearchFailed,
		core.InteractionTypeSearchDegraded, core.InteractionTypePlaybackHealth, core.InteractionTypeDetailHealth,
		core.InteractionTypeAcquisitionUi, core.InteractionTypeClientError,
		core.InteractionTypeUserAction, core.InteractionTypeFailureShown,
		core.InteractionTypeSseReconnect, core.InteractionTypeOutboxFlushFailed, core.InteractionTypeDownloadFailed,
		core.InteractionTypeDiscographyObserved, core.InteractionTypeScreenView, core.InteractionTypePlayStart,
		core.InteractionTypeActionPerformed,
	}
	for _, et := range types {
		t.Run(et.String(), func(t *testing.T) {
			parsed := core.ParseInteractionType(et.String())
			if parsed != et {
				t.Errorf("round-trip: got %v, want %v", parsed, et)
			}
		})
	}
}

func TestInteractionType_ClientSubmittable(t *testing.T) {
	tests := []struct {
		et   core.InteractionType
		want bool
	}{
		{core.InteractionTypeUnknown, false},
		{core.InteractionTypeSearchPerformed, false},
		{core.InteractionTypeResultsShown, true},
		{core.InteractionTypeResultClicked, true},
		{core.InteractionTypePlay, true},
		{core.InteractionTypeSkip, true},
		{core.InteractionTypeCompleted, true},
		{core.InteractionTypeLibraryAdd, true},
		{core.InteractionTypeWrongAlbum, true},
		{core.InteractionTypeSearchFailed, true},
		{core.InteractionTypeSearchDegraded, true},
		{core.InteractionTypePlaybackHealth, true},
		{core.InteractionTypeDetailHealth, true},
		{core.InteractionTypeAcquisitionUi, true},
		{core.InteractionTypeClientError, true},
		{core.InteractionTypeUserAction, true},
		{core.InteractionTypeFailureShown, true},
		{core.InteractionTypeSseReconnect, true},
		{core.InteractionTypeOutboxFlushFailed, true},
		{core.InteractionTypeDownloadFailed, true},
		{core.InteractionTypeActionPerformed, true},
		{core.InteractionTypeDiscographyObserved, false},
		{core.InteractionTypeAuthFailed, false},
		{core.InteractionTypeScreenView, true},
		{core.InteractionTypePlayStart, true},
		{core.InteractionType(999), false},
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
