package telemetry_test

import (
	"altune/api/shared/telemetry"
	"encoding/json"
	"testing"
)

func actionAfter(t *testing.T, action string) string {
	t.Helper()
	raw, err := json.Marshal(action)
	if err != nil {
		t.Fatalf("encode %q: %v", action, err)
	}
	out := telemetry.CurrentPayload(map[string]json.RawMessage{"action": raw})
	var got string
	if err := json.Unmarshal(out["action"], &got); err != nil {
		t.Fatalf("decode %s: %v", out["action"], err)
	}
	return got
}

func TestCurrentPayload_RenamesOnlyTheOldModulePrefixesOfAnAction(t *testing.T) {
	tests := map[string]string{
		"detail.save":                "search.detail.save",
		"detail.artist.top_track":    "search.detail.artist.top_track",
		"discover.history.clear":     "search.history.clear",
		"acquisition.paused":         "download.paused",
		"playlists.create.confirm":   "library.playlists.create.confirm",
		"search.detail.save":         "search.detail.save",
		"library.retry":              "library.retry",
		"playlist.rename":            "playlist.rename",
		"detailed.save":              "detailed.save",
		"discoverable.thing":         "discoverable.thing",
		"":                           "",
		"playback.queue.open_detail": "playback.queue.open_detail",
	}
	for old, want := range tests {
		if got := actionAfter(t, old); got != want {
			t.Errorf("action %q became %q, want %q", old, got, want)
		}
	}
}

func TestCurrentPayload_IsIdempotent(t *testing.T) {
	for _, old := range []string{"detail.save", "discover.row.open", "acquisition.paused", "playlists.create.cancel"} {
		once := actionAfter(t, old)
		if twice := actionAfter(t, once); twice != once {
			t.Errorf("renaming %q twice gave %q, once gave %q", old, twice, once)
		}
	}
}

func TestCurrentPayload_RewritesTheActionAndLeavesTheInputAlone(t *testing.T) {
	in := map[string]json.RawMessage{
		"action":  json.RawMessage(`"detail.save"`),
		"outcome": json.RawMessage(`"tapped"`),
	}

	out := telemetry.CurrentPayload(in)

	if string(out["action"]) != `"search.detail.save"` {
		t.Errorf("action = %s, want search.detail.save", out["action"])
	}
	if string(out["outcome"]) != `"tapped"` {
		t.Errorf("outcome = %s, want it untouched", out["outcome"])
	}
	if string(in["action"]) != `"detail.save"` {
		t.Errorf("the caller's payload changed to %s", in["action"])
	}
}

func TestCurrentPayload_RenamesTheSurfaceOfAFailureLikeAnAction(t *testing.T) {
	in := map[string]json.RawMessage{
		"surface": json.RawMessage(`"detail.lateral_nav"`),
		"action":  json.RawMessage(`"discover.row.open"`),
		"message": json.RawMessage(`"detail.not_a_name"`),
	}

	out := telemetry.CurrentPayload(in)

	for key, want := range map[string]string{
		"surface": `"search.detail.lateral_nav"`,
		"action":  `"search.row.open"`,
		"message": `"detail.not_a_name"`,
	} {
		if string(out[key]) != want {
			t.Errorf("%s = %s, want %s", key, out[key], want)
		}
	}
	if string(in["surface"]) != `"detail.lateral_nav"` {
		t.Errorf("the caller's payload changed to %s", in["surface"])
	}
}

func TestCurrentPayload_PassesThroughWhatItCannotRename(t *testing.T) {
	tests := map[string]map[string]json.RawMessage{
		"no action":         {"outcome": json.RawMessage(`"tapped"`)},
		"action not text":   {"action": json.RawMessage(`42`)},
		"action is null":    {"action": json.RawMessage(`null`)},
		"already current":   {"action": json.RawMessage(`"search.detail.save"`)},
		"unrelated action":  {"action": json.RawMessage(`"library.retry"`)},
		"nil payload":       nil,
		"empty payload":     {},
		"not a json string": {"action": json.RawMessage(`{"a":1}`)},
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			out := telemetry.CurrentPayload(in)

			if len(out) != len(in) {
				t.Fatalf("payload has %d keys, want %d", len(out), len(in))
			}
			for k, v := range in {
				if string(out[k]) != string(v) {
					t.Errorf("%s = %s, want %s", k, out[k], v)
				}
			}
		})
	}
}
