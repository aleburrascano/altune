package eventfields_test

import (
	"altune/api/shared/eventfields"
	"encoding/json"
	"strings"
	"testing"
)

func payload(t *testing.T, text string) map[string]json.RawMessage {
	t.Helper()
	var p map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCheckAcceptsWhatTheCatalogDeclares(t *testing.T) {
	cases := map[string][2]string{
		"rows with an empty signature":                       {"results_shown", `{"results":[{"result_signature":"","position":0,"provider":"deezer","confidence":"high"}]}`},
		"null for an optional field":                         {"play", `{"dwell_ms":null,"track_id":"t-1"}`},
		"an undeclared field":                                {"result_clicked", `{"title":"anything","kind":"track"}`},
		"an event with no declaration":                       {"not_in_catalog", `{"x":"y"}`},
		"an Expo route with groups":                          {"screen_view", `{"route":"/(tabs)/home"}`},
		"an Expo route with a segment":                       {"screen_view", `{"route":"/(tabs)/library/playlist/[id]"}`},
		"the web route for no match":                         {"screen_view", `{"route":"*"}`},
		"a screen with its route":                            {"screen_view", `{"route":"/library/featuring","screen":"library_featuring"}`},
		"the screen for no match":                            {"screen_view", `{"route":"*","screen":"not_found"}`},
		"the recovery screen a signed-in person sees":        {"screen_view", `{"route":"/reset-password","screen":"reset_password"}`},
		"a signed-out screen":                                {"screen_view", `{"route":"/sign-in","screen":"sign_in"}`},
		"an action":                                          {"action_performed", `{"action":"app-shell.tab.select"}`},
		"a server key in the shape the search module issues": {"play", `{"result_signature":"track|owned song|ada artist"}`},
		"a server key with accents":                          {"play", `{"result_signature":"album|ünïcode record|ada"}`},
		"since launch beyond a day":                          {"play_start", `{"since_launch_ms":90000000}`},
		"an id with a slash":                                 {"screen_view", `{"route":"/library/albums"}`},
		"the implicit correlation id":                        {"play_start", `{"correlation_id":"c0ffee01"}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if err := eventfields.Check(c[0], payload(t, c[1])); err != nil {
				t.Fatalf("want accepted, got %v", err)
			}
		})
	}
}

func TestCheckRefusesADeclaredFieldOfTheWrongShape(t *testing.T) {
	cases := map[string][3]string{
		"a string for a number":        {"play", `{"dwell_ms":"4000"}`, "payload.dwell_ms"},
		"a fraction for integer":       {"play", `{"dwell_ms":1.5}`, "whole number"},
		"a negative number":            {"play", `{"dwell_ms":-1}`, "payload.dwell_ms"},
		"a number over the cap":        {"play_start", `{"start_ms":86400001}`, "payload.start_ms"},
		"a string for a boolean":       {"play_start", `{"cache_hit":"yes"}`, "payload.cache_hit"},
		"an enum value unknown":        {"result_clicked", `{"confidence":"certain"}`, "payload.confidence"},
		"an id with a space":           {"result_clicked", `{"provider":"deez er"}`, "letters, digits"},
		"an id with text":              {"screen_view", `{"route":"Taylor Swift"}`, "payload.route"},
		"a screen the catalog lacks":   {"screen_view", `{"screen":"nowhere"}`, "payload.screen"},
		"an id too long":               {"result_clicked", `{"provider":"` + strings.Repeat("a", 33) + `"}`, "at most 32"},
		"a diagnostic too long":        {"client_error", `{"message":"` + strings.Repeat("m", 502) + `"}`, "at most 501"},
		"too many rows":                {"search_degraded", `{"degraded_providers":[` + strings.Repeat(`{"provider":"a"},`, 32) + `{"provider":"a"}]}`, "at most 32 rows"},
		"a row that is a string":       {"results_shown", `{"results":["x"]}`, "payload.results[0]"},
		"a bad value in a row":         {"results_shown", `{"results":[{"position":-3}]}`, "payload.results[0].position"},
		"rows that are an object":      {"results_shown", `{"results":{}}`, "must be a list"},
		"a server key over its cap":    {"play", `{"result_signature":"` + strings.Repeat("a", 4097) + `"}`, "at most 4096"},
		"a control character in a key": {"play", `{"result_signature":"a\u0085b"}`, "payload.result_signature"},
		"a bad implicit id":            {"play", `{"correlation_id":"a b"}`, "payload.correlation_id"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := eventfields.Check(c[0], payload(t, c[1]))
			if err == nil {
				t.Fatal("want a violation, got none")
			}
			if !strings.HasPrefix(err.Error(), "payload.") {
				t.Fatalf("want a message naming the payload field, got %q", err.Error())
			}
			if !strings.Contains(err.Error(), c[2]) {
				t.Fatalf("want %q in %q", c[2], err.Error())
			}
		})
	}
}
