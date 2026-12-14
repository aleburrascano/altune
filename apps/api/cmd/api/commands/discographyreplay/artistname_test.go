package discographyreplay_test

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeezerNames_ReadsTheNameOfTheArtistTheIDNames(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/artist/42" {
			_, _ = w.Write([]byte(`{"error": {"type": "DataException", "message": "no data", "code": 800}}`))
			return
		}
		_, _ = w.Write([]byte(`{"id": 42, "name": " Some Artist "}`))
	}))
	defer server.Close()
	names := discographyreplay.NewDeezerNames(server.Client(), server.URL)

	got, err := names.ArtistName(t.Context(), "deezer", "42")
	if err != nil || got != "Some Artist" {
		t.Errorf("ArtistName(42) = %q, %v; want Some Artist", got, err)
	}
	if got, err := names.ArtistName(t.Context(), "deezer", "7"); err == nil {
		t.Errorf("ArtistName(7) = %q, nil; want the provider's error", got)
	}
	if got, err := names.ArtistName(t.Context(), "spotify", "42"); err == nil {
		t.Errorf("ArtistName(spotify) = %q, nil; want a refusal, only deezer is looked up", got)
	}
}

func TestDeezerNames_RefusesAnEmptyNameAndAServerFailure(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"id": 42, "name": "  "}`))
	}))
	defer server.Close()
	names := discographyreplay.NewDeezerNames(server.Client(), server.URL)

	if got, err := names.ArtistName(t.Context(), "deezer", "42"); err == nil {
		t.Errorf("empty name: ArtistName = %q, nil; want an error", got)
	}
	status = http.StatusInternalServerError
	if got, err := names.ArtistName(t.Context(), "deezer", "42"); err == nil {
		t.Errorf("server failure: ArtistName = %q, nil; want an error", got)
	}
}
