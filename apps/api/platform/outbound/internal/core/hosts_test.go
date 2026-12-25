package core_test

import (
	"altune/api/platform/outbound/internal/core"
	"testing"
)

func TestPacedHosts_HoldEachProvidersOwnLimit(t *testing.T) {
	paced := core.PacedHosts()
	cases := map[string]core.HostLimit{
		"musicbrainz.org":  {PerSecond: 1, Burst: 1, BoundedQueue: true},
		"api.discogs.com":  {PerSecond: 1, Burst: 1, BoundedQueue: true},
		"itunes.apple.com": {PerSecond: 0.25, Burst: 4, BoundedQueue: true},
		"api.deezer.com":   {PerSecond: 5, Burst: 4},
		"api.acoustid.org": {PerSecond: 3, Burst: 3},
		"www.youtube.com":  {PerSecond: 5, Burst: 1},

		"api.listenbrainz.org": {PerSecond: 1, Burst: 1},
		"www.wikidata.org":     {PerSecond: 1, Burst: 1, BoundedQueue: true},
	}
	for host, want := range cases {
		if got, ok := paced[host]; !ok || got != want {
			t.Errorf("%s = %+v (listed %v), want %+v", host, got, ok, want)
		}
	}
	if _, ok := paced["unlisted.example.com"]; ok {
		t.Error("an unlisted host is paced")
	}
}

func TestPacedHosts_GivesACopySoNoCallerChangesTheTable(t *testing.T) {
	core.PacedHosts()["musicbrainz.org"] = core.HostLimit{PerSecond: 100, Burst: 100}

	if got := core.PacedHosts()["musicbrainz.org"]; got.PerSecond != 1 {
		t.Fatalf("musicbrainz.org = %+v after a caller wrote to its copy, want 1 per second", got)
	}
}

func TestIsRefusal_DecidesByStatusAndHost(t *testing.T) {
	cases := []struct {
		host   string
		status int
		want   bool
	}{
		{"api.deezer.com", 403, true},
		{"api.deezer.com", 429, true},
		{"musicbrainz.org", 503, true},
		{"api.deezer.com", 503, false},
		{"musicbrainz.org", 500, false},
		{"musicbrainz.org", 404, false},
		{"api.deezer.com", 200, false},
	}
	for _, c := range cases {
		if got := core.IsRefusal(c.host, c.status); got != c.want {
			t.Errorf("IsRefusal(%s, %d) = %v, want %v", c.host, c.status, got, c.want)
		}
	}
}
