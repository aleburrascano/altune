package ytdlp_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/core"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var searchSpec = regexp.MustCompile(`^\w+search\d*:(.+)$`)

func fakeYtDlpLoggingArgs(t *testing.T) string {
	t.Helper()
	log := filepath.Join(t.TempDir(), "args.log")
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\" >> '" + log + "'; done\n"
	writeFakeYtDlp(t, script)
	return log
}

func searchedQueries(t *testing.T, req core.FindRequest) []string {
	t.Helper()
	log := fakeYtDlpLoggingArgs(t)
	source := ytdlp.NewSource(ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep))
	if _, err := source.Find(t.Context(), req); err != nil {
		t.Fatalf("Find: %v", err)
	}
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("read yt-dlp args: %v", err)
	}
	var queries []string
	for _, arg := range strings.Split(string(raw), "\n") {
		if m := searchSpec.FindStringSubmatch(arg); len(m) > 1 && !slices.Contains(queries, m[1]) {
			queries = append(queries, m[1])
		}
	}
	return queries
}

func TestFind_SearchesYtDlpWithTheTracksQueries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		req         core.FindRequest
		wantQueries []string
		wantMin     int
	}{
		{
			name: "basic track produces title+artist queries",
			req:  core.FindRequest{Title: "Blinding Lights", Artist: "The Weeknd"},
			wantQueries: []string{
				"Blinding Lights The Weeknd",
				"Blinding Lights The Weeknd audio",
			},
			wantMin: 2,
		},
		{
			name: "track with album adds album query",
			req:  core.FindRequest{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding"},
			wantQueries: []string{
				"Circles Post Malone",
				"Circles Post Malone Hollywood's Bleeding",
				"Circles Post Malone audio",
			},
			wantMin: 3,
		},
		{
			name: "track with ISRC includes ISRC as first query",
			req:  core.FindRequest{Title: "HUMBLE.", Artist: "Kendrick Lamar", ISRC: "USUM71700626"},
			wantQueries: []string{
				"USUM71700626",
				"HUMBLE. Kendrick Lamar",
			},
			wantMin: 3,
		},
		{
			name:    "empty album skips album query",
			req:     core.FindRequest{Title: "Song", Artist: "Artist", Album: ""},
			wantMin: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := searchedQueries(t, tt.req)
			if len(queries) < tt.wantMin {
				t.Errorf("expected at least %d queries, got %d: %v", tt.wantMin, len(queries), queries)
			}
			for _, want := range tt.wantQueries {
				if !slices.Contains(queries, want) {
					t.Errorf("expected query %q in %v", want, queries)
				}
			}
		})
	}
}
