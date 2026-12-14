package domain_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"encoding/json"
	"os"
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
}

type catalogEvent struct {
	Name    string            `json:"name"`
	Channel string            `json:"channel"`
	Status  string            `json:"status"`
	Senders map[string]string `json:"senders"`
	Aliases []string          `json:"aliases"`
	Session json.RawMessage   `json:"session"`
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

func checkAcceptedAsDeclared(t *testing.T, event catalogEvent) {
	t.Helper()
	got, ok := domain.ParseClientEventType(event.Name)
	if !ok || string(got) != event.Name {
		t.Errorf("ParseClientEventType(%q) = %q, %v, want it accepted as itself", event.Name, got, ok)
		return
	}
	for _, alias := range event.Aliases {
		if aliased, ok := domain.ParseClientEventType(alias); !ok || aliased != got {
			t.Errorf("ParseClientEventType(%q) = %q, %v, want %q", alias, aliased, ok, got)
		}
	}
}

func checkRefused(t *testing.T, event catalogEvent, why string) {
	t.Helper()
	if _, ok := domain.ParseClientEventType(event.Name); ok {
		t.Errorf("ParseClientEventType(%q) accepted %s", event.Name, why)
	}
}

func TestParseClientEventType_AcceptsExactlyTheOperationalEventsSomeoneSends(t *testing.T) {
	sent := 0
	for _, event := range readCatalog(t).Events {
		switch {
		case event.Channel != "operational":
			checkRefused(t, event, "a discovery event")
		case event.Status == "legacy":
			sent++
			checkAcceptedAsDeclared(t, event)
		case len(event.Senders) == 0:
			checkRefused(t, event, "an event no platform sends")
		case event.Senders["server"] != "":
			checkRefused(t, event, "an event only the server sends")
			if _, ok := domain.ParseServerEventType(event.Name); !ok {
				t.Errorf("ParseServerEventType(%q) refused an event the server sends", event.Name)
			}
		default:
			sent++
			checkAcceptedAsDeclared(t, event)
		}
	}
	if sent == 0 {
		t.Fatal("the event catalog lists no operational event that is sent")
	}
}

func TestParseClientEventType_AcceptsALiveEvent(t *testing.T) {
	if _, ok := domain.ParseClientEventType("failure_shown"); !ok {
		t.Error("ParseClientEventType(\"failure_shown\") refused a live event")
	}
}

func TestClientEvent_Validate(t *testing.T) {
	const eventID = "6f1c2f6e-8f3a-4f0e-9d1c-0a3b6a8c9d10"
	cases := map[string]struct {
		event   domain.ClientEvent
		wantErr string
	}{
		"a bare screen view with an id is fine":    {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID}, ""},
		"a client error with an event id is fine":  {domain.ClientEvent{Type: domain.ClientEventClientError, EventId: eventID}, ""},
		"an event id must be a uuid":               {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: "nope"}, "non-nil UUID"},
		"a nil uuid is refused":                    {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: "00000000-0000-0000-0000-000000000000"}, "non-nil UUID"},
		"too many payload keys":                    {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: manyKeys(domain.MaxClientEventPayloadKeys + 1)}, "at most 32 keys"},
		"a payload at the key limit is fine":       {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: manyKeys(domain.MaxClientEventPayloadKeys)}, ""},
		"a NUL in a payload string is refused":     {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: domain.Payload{"k": json.RawMessage(`"a\u0000b"`)}}, "valid UTF-8 without NUL"},
		"invalid UTF-8 in a nested key is refused": {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: domain.Payload{"k": json.RawMessage("{\"\xff\":1}")}}, "valid UTF-8 without NUL"},
		"a route pattern is a fine screen view":    {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: domain.Payload{"route": json.RawMessage(`"/library/albums"`)}}, ""},
		"typed text in a route is refused":         {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: domain.Payload{"route": json.RawMessage(`"Taylor Swift"`)}}, "payload.route"},
		"an undeclared field is stored":            {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: domain.Payload{"title": json.RawMessage(`"First Light"`)}}, ""},
		"a play start time of text is refused":     {domain.ClientEvent{Type: domain.ClientEventPlayStart, EventId: eventID, Payload: domain.Payload{"start_ms": json.RawMessage(`"fast"`)}}, "payload.start_ms"},
		"an oversized payload is refused":          {domain.ClientEvent{Type: domain.ClientEventScreenView, EventId: eventID, Payload: domain.Payload{"k": json.RawMessage(`"` + strings.Repeat("x", domain.MaxClientEventPayloadBytes) + `"`)}}, "at most 8192 bytes"},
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

func TestClientEvent_RefusesAnEventWithoutAnEventID(t *testing.T) {
	cases := map[string]domain.ClientEvent{
		"a bare screen view":  {Type: domain.ClientEventScreenView},
		"a client error":      {Type: domain.ClientEventClientError},
		"a payload but no id": {Type: domain.ClientEventScreenView, Payload: domain.Payload{"k": json.RawMessage(`1`)}},
	}
	for name, event := range cases {
		t.Run(name, func(t *testing.T) {
			err := event.Validate()

			if err == nil || !strings.Contains(err.Error(), "event_id is required") {
				t.Fatalf("Validate() = %v, want an error mentioning \"event_id is required\"", err)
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
