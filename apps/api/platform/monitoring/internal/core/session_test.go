package core_test

import (
	"altune/api/platform/monitoring/internal/core"
	"encoding/json"
	"strings"
	"testing"
)

const sessionTestEventID = "0b1f4f1e-6c52-4a43-9c53-6f5c3a1d2e10"

func textPayload(pairs ...string) core.Payload {
	payload := core.Payload{}
	for i := 0; i+1 < len(pairs); i += 2 {
		payload[pairs[i]] = json.RawMessage(`"` + pairs[i+1] + `"`)
	}
	return payload
}

func TestParseOpenEventType_AcceptsExactlyTheEventsThatDoNotNeedASession(t *testing.T) {
	accepted := 0
	for _, event := range readCatalog(t).Events {
		wanted := event.Channel == "operational" && len(event.Session) > 0 && string(event.Session) != `"required"`
		if _, ok := core.ParseOpenEventType(event.Name); ok != wanted {
			t.Errorf("ParseOpenEventType(%q) accepted = %v, want %v", event.Name, ok, wanted)
		}
		if wanted {
			accepted++
		}
	}
	if accepted == 0 {
		t.Fatal("the event catalog lists no event that is sent without a session")
	}
}

func TestClientEvent_RefusesAnEventThatBelongsToTheSignedOutEndpoint(t *testing.T) {
	cases := []struct {
		name    string
		kind    core.ClientEventType
		payload core.Payload
		refused bool
	}{
		{"a signed-out screen", core.ClientEventScreenView, textPayload("screen", "sign_in", "route", "/sign-in"), true},
		{"a signed-in screen", core.ClientEventScreenView, textPayload("screen", "search", "route", "/search"), false},
		{"a sign-in failure", core.ClientEventFailureShown, textPayload("area", "signin"), true},
		{"a download failure", core.ClientEventFailureShown, textPayload("area", "download"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := core.ClientEvent{Type: tc.kind, EventId: sessionTestEventID, Payload: tc.payload}.Validate()

			named := err != nil && strings.Contains(err.Error(), "signed-out endpoint")
			if named != tc.refused {
				t.Errorf("Validate() = %v, want a refusal naming the signed-out endpoint: %v", err, tc.refused)
			}
		})
	}
}

func TestOpenClientEvent_RefusesAScreenThatNeedsASession(t *testing.T) {
	event := core.OpenClientEvent{
		Type: core.OpenEventScreenView, EventId: sessionTestEventID, Platform: "web", AppVersion: "1.0.0",
		Payload: textPayload("screen", "search", "route", "/search"),
	}

	err := event.Validate()

	if err == nil || !strings.Contains(err.Error(), "payload.screen") {
		t.Errorf("Validate() = %v, want a refusal of payload.screen", err)
	}
}
