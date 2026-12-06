package domain_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestParseClientEventType_OnlyOperationalTypesAreOurs(t *testing.T) {
	for _, name := range []string{"client_error", "acquisition_ui", "playback_health", "screen_view"} {
		if _, ok := domain.ParseClientEventType(name); !ok {
			t.Errorf("ParseClientEventType(%q) refused an operational type", name)
		}
	}
	for _, name := range []string{"", "results_shown", "play", "skip", "library_add", "search_performed", "auth_failed"} {
		if _, ok := domain.ParseClientEventType(name); ok {
			t.Errorf("ParseClientEventType(%q) accepted a type another module owns", name)
		}
	}
}

func TestParseClientEventType_OldNamesAreStoredUnderTheNewOnes(t *testing.T) {
	for old, want := range map[string]string{
		"detail_health":        "search_detail_health",
		"acquisition_ui":       "download_ui",
		"search_detail_health": "search_detail_health",
		"download_ui":          "download_ui",
	} {
		got, ok := domain.ParseClientEventType(old)
		if !ok || string(got) != want {
			t.Errorf("ParseClientEventType(%q) = %q, %v, want %q", old, got, ok, want)
		}
	}
	downloadUI, _ := domain.ParseClientEventType("acquisition_ui")
	if !downloadUI.RequiresEventID() {
		t.Error("the renamed download_ui lost its event id requirement")
	}
}

func TestClientEvent_Validate(t *testing.T) {
	const eventID = "6f1c2f6e-8f3a-4f0e-9d1c-0a3b6a8c9d10"
	cases := map[string]struct {
		event   domain.ClientEvent
		wantErr string
	}{
		"a bare screen view is fine":               {domain.ClientEvent{Type: domain.ClientEventScreenView}, ""},
		"a client error needs an event id":         {domain.ClientEvent{Type: domain.ClientEventClientError}, "event_id is required"},
		"a client error with an event id is fine":  {domain.ClientEvent{Type: domain.ClientEventClientError, EventId: eventID}, ""},
		"an event id must be a uuid":               {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: "nope"}, "non-nil UUID"},
		"a nil uuid is refused":                    {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: "00000000-0000-0000-0000-000000000000"}, "non-nil UUID"},
		"too many payload keys":                    {domain.ClientEvent{Type: domain.ClientEventScreenView, Payload: manyKeys(domain.MaxClientEventPayloadKeys + 1)}, "at most 32 keys"},
		"a payload at the key limit is fine":       {domain.ClientEvent{Type: domain.ClientEventScreenView, Payload: manyKeys(domain.MaxClientEventPayloadKeys)}, ""},
		"a NUL in a payload string is refused":     {domain.ClientEvent{Type: domain.ClientEventScreenView, Payload: domain.Payload{"k": json.RawMessage(`"a\u0000b"`)}}, "valid UTF-8 without NUL"},
		"invalid UTF-8 in a nested key is refused": {domain.ClientEvent{Type: domain.ClientEventScreenView, Payload: domain.Payload{"k": json.RawMessage("{\"\xff\":1}")}}, "valid UTF-8 without NUL"},
		"an oversized payload is refused":          {domain.ClientEvent{Type: domain.ClientEventScreenView, Payload: domain.Payload{"k": json.RawMessage(`"` + strings.Repeat("x", domain.MaxClientEventPayloadBytes) + `"`)}}, "at most 8192 bytes"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.event.Validate()

			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("Validate() = %v, want nil", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("Validate() = %v, want an error mentioning %q", err, tc.wantErr)
			}
		})
	}
}

func manyKeys(n int) domain.Payload {
	m := make(domain.Payload, n)
	for i := range n {
		m[strings.Repeat("k", i+1)] = json.RawMessage(strconv.Itoa(i))
	}
	return m
}
