package handler_test

import (
	"altune/api/shared/apispec/apispectest"
	"encoding/json"
	"net/http"
	"testing"
)

func sourceOf(t *testing.T, body []byte) string {
	t.Helper()
	var state map[string]json.RawMessage
	if err := json.Unmarshal(body, &state); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	return string(state["source"])
}

func TestWire_QueueStateSourceIsTheVariantTheStoredSourceNames(t *testing.T) {
	const playlistId = "5d1c3f0e-6f4e-4f55-9a4e-0d6a2c0c9b11"
	cases := []struct {
		name     string
		sourceId string
		want     string
	}{
		{"playlist", "playlist:" + playlistId + ":Road+trip", `{"kind":"playlist","playlist_id":"` + playlistId + `","name":"Road trip"}`},
		{"nameless playlist", "playlist:" + playlistId + ":", `{"kind":"playlist","playlist_id":"` + playlistId + `"}`},
		{"library", "library", `{"kind":"library"}`},
		{"search", "search:radiohead", `{"kind":"search","query":"radiohead"}`},
		{"search without a query", "search", `{"kind":"search"}`},
		{"no source is absent", "", ``},
	}
	spec := playbackSpec(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := wireGet(t, tc.sourceId, artworkNowPlaying{})

			if got := sourceOf(t, body); got != tc.want {
				t.Errorf("source = %s, want %s", got, tc.want)
			}
			apispectest.ResponseConforms(t, spec, http.MethodGet, queueStatePath, http.StatusOK, body)
		})
	}
}
