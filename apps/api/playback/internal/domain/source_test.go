package domain_test

import (
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/requestuser"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/quick"
)

type sourceDTO struct {
	Kind       string `json:"kind"`
	PlaylistId string `json:"playlist_id"`
	Name       string `json:"name"`
	Query      string `json:"query"`
}

func formatSource(t *testing.T, source domain.QueueSource, fallback string) (string, error) {
	t.Helper()
	saved, err := saveQueue(t, service.SaveQueueStateInput{Source: source, LegacySourceId: domain.SourceID(fallback)})
	if err != nil {
		return "", err
	}
	return string(saved.SourceId), nil
}

func sourceRead(t *testing.T, storedSourceId string) *sourceDTO {
	t.Helper()
	user := testUser()
	store := &storeSpy{stored: &domain.QueueState{UserId: user, TrackIds: []domain.TrackID{}, NaturalOrder: []domain.TrackID{}, SourceId: domain.SourceID(storedSourceId)}}
	routes := newQueueHandler(t, handler.QueueHandlerDeps{Service: newQueueService(t, store, noNowPlaying{}, clock.Now), Limit: handler.DefaultQueueSaveLimit(), Clock: clock.Now, Metrics: noopRateLimitMetrics{}}).Routes()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/queue-state", nil)
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), user))
	rec := httptest.NewRecorder()

	routes.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /queue-state = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Source *sourceDTO `json:"source"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode queue state: %v", err)
	}
	return body.Source
}

func dtoOf(source domain.QueueSource) *sourceDTO {
	return &sourceDTO{Kind: string(source.Kind), PlaylistId: string(source.PlaylistId), Name: source.Name, Query: source.Query}
}

func TestQueueSource_RoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		source domain.QueueSource
	}{
		{"library", domain.QueueSource{Kind: "library"}},
		{"playlist", domain.QueueSource{Kind: "playlist", PlaylistId: "abc", Name: "Road trip"}},
		{"playlist name with colon", domain.QueueSource{Kind: "playlist", PlaylistId: "abc", Name: "Best of: 2019"}},
		{"playlist id with colon", domain.QueueSource{Kind: "playlist", PlaylistId: "a:b", Name: "x"}},
		{"playlist id with colon no name", domain.QueueSource{Kind: "playlist", PlaylistId: "a:b:c"}},
		{"playlist id with percent", domain.QueueSource{Kind: "playlist", PlaylistId: "a%b", Name: "y"}},
		{"search", domain.QueueSource{Kind: "search", Query: "boards of canada"}},
		{"search without query", domain.QueueSource{Kind: "search"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored, err := formatSource(t, tt.source, "")
			if err != nil {
				t.Fatalf("save %+v: %v", tt.source, err)
			}
			if stored != tt.source.String() {
				t.Errorf("stored source_id = %q, want %q", stored, tt.source.String())
			}

			if got, want := sourceRead(t, stored), dtoOf(tt.source); *got != *want {
				t.Errorf("round trip = %+v, want %+v", got, want)
			}
		})
	}
}

var unreadableTokens = map[string]string{
	"empty":                     "",
	"unknown kind":              "mixtape:7",
	"malformed search":          "search:%ZZ",
	"malformed playlist id":     "playlist:%ZZ:name",
	"malformed playlist name":   "playlist:abc:%ZZ",
	"idless playlist":           "playlist:",
	"idless playlist, no name":  "playlist::",
	"idless playlist with name": "playlist::Road+trip",
}

func TestParseQueueSource_UnreadableTokensReadAsNoSource(t *testing.T) {
	for name, token := range unreadableTokens {
		t.Run(name, func(t *testing.T) {
			if got := sourceRead(t, token); got != nil {
				t.Errorf("stored source_id %q read back as %+v, want no source", token, got)
			}
		})
	}
}

func TestQueueSource_StringZero(t *testing.T) {
	if got := (domain.QueueSource{}).String(); got != "" {
		t.Errorf("String() = %q, want empty", got)
	}
}

func TestFormatQueueSource_UnknownKindIsValidationError(t *testing.T) {
	_, err := formatSource(t, domain.QueueSource{Kind: "album", PlaylistId: "xyz"}, "album:xyz")
	if err == nil {
		t.Fatal("expected an unknown non-empty kind to be rejected, got nil error")
	}
	validationCode(t, err)
}

func TestFormatQueueSource_IdlessPlaylistStoresNoSourceInsteadOfFailing(t *testing.T) {
	for name, source := range map[string]domain.QueueSource{
		"no id":       {Kind: "playlist"},
		"no id, name": {Kind: "playlist", Name: "Road trip"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := formatSource(t, source, "")
			if err != nil {
				t.Fatalf("a playlist source naming no playlist must not fail the save: %v", err)
			}
			if got != "" {
				t.Errorf("formatSource(%+v) = %q, want no stored source", source, got)
			}
		})
	}
}

func TestFormatQueueSource_IdlessPlaylistFallbackStoresNoSource(t *testing.T) {
	for _, fallback := range []string{"playlist:", "playlist::", "playlist::Road+trip"} {
		got, err := formatSource(t, domain.QueueSource{}, fallback)
		if err != nil {
			t.Errorf("legacy source_id %q naming no playlist must not fail the save: %v", fallback, err)
			continue
		}
		if got != "" {
			t.Errorf("formatSource(zero, %q) = %q, want no stored source", fallback, got)
		}
	}
}

func TestFormatQueueSource_PlaylistWithIdFormats(t *testing.T) {
	got, err := formatSource(t, domain.QueueSource{Kind: "playlist", PlaylistId: "abc", Name: "Road trip"}, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "playlist:abc:Road+trip" {
		t.Errorf("formatSource(playlist) = %q, want %q", got, "playlist:abc:Road+trip")
	}
}

func TestFormatQueueSource_KnownKindFormats(t *testing.T) {
	got, err := formatSource(t, domain.QueueSource{Kind: "library"}, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "library" {
		t.Errorf("formatSource(library) = %q, want %q", got, "library")
	}
}

func TestFormatQueueSource_ZeroSourceFallsBackToSourceId(t *testing.T) {
	got, err := formatSource(t, domain.QueueSource{}, "search:legacy")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "search:legacy" {
		t.Errorf("formatSource(zero) = %q, want fallback %q", got, "search:legacy")
	}
}

func TestFormatQueueSource_EmptyFallbackStaysEmpty(t *testing.T) {
	got, err := formatSource(t, domain.QueueSource{}, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("formatSource(zero, \"\") = %q, want empty", got)
	}
}

func TestFormatQueueSource_GarbageFallbackIsValidationError(t *testing.T) {
	_, err := formatSource(t, domain.QueueSource{}, "mixtape:7")
	if err == nil {
		t.Fatal("expected garbage legacy source_id to be rejected, got nil error")
	}
	validationCode(t, err)
}

func TestFormatQueueSource_EachRejectionHasItsOwnCode(t *testing.T) {
	tests := []struct {
		name     string
		source   domain.QueueSource
		fallback string
		wantCode string
	}{
		{
			name:     "unknown source kind",
			source:   domain.QueueSource{Kind: "album", PlaylistId: "xyz"},
			fallback: "album:xyz",
			wantCode: "playback.unknown_source_kind",
		},
		{
			name:     "undecodable legacy source_id",
			fallback: "mixtape:7",
			wantCode: "playback.unrecognized_source_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := formatSource(t, tt.source, tt.fallback)

			if got := validationCode(t, err); got != tt.wantCode {
				t.Errorf("code = %q, want %q", got, tt.wantCode)
			}
		})
	}
}

func TestFormatQueueSource_LegitimateFallbacksAccepted(t *testing.T) {
	for _, fallback := range []string{
		"library",
		"search",
		"search:boards of canada",
		"playlist:abc:Road trip",
		"playlist:a%3Ab:x",
	} {
		got, err := formatSource(t, domain.QueueSource{}, fallback)
		if err != nil {
			t.Errorf("legitimate fallback %q rejected: %v", fallback, err)
			continue
		}
		if got != fallback {
			t.Errorf("legitimate fallback %q rewritten to %q", fallback, got)
		}
	}
}

func TestFormatQueueSource_EveryAcceptedKindFormatsToNonEmptyToken(t *testing.T) {
	for _, kind := range []domain.SourceKind{"library", "playlist", "search"} {
		got, err := formatSource(t, domain.QueueSource{Kind: kind, PlaylistId: "abc"}, "")
		if err != nil {
			t.Fatalf("formatSource(%q) error: %v", kind, err)
		}
		if got == "" {
			t.Errorf("formatSource(%q) = empty token", kind)
		}
	}
}

var codecSeeds = []string{
	"", "%", "%4", "%Z", "%ZZ", "%4G", "%G4", "%e9", "%E9", "100%", "%%41", "a+b", "a b", "+", "%2B", "%20", "~-_.",
	"Sigur Rós", "東京", "🎵 mix", "Caf%C3%A9", "%F0%9F%8E%B5", "a:b/c?d=e&f", "\x00\xff\xc3",
}

func codecCases() []string {
	cases := append([]string{}, codecSeeds...)
	for b := 0; b < 256; b++ {
		c := string([]byte{byte(b)})
		cases = append(cases, c, "%"+c+"0", "%0"+c)
	}
	for r := rune(0x80); r < 0x800; r++ {
		cases = append(cases, string(r))
	}
	for r := rune(0x800); r < 0x10000; r += 0x1000 {
		cases = append(cases, string(r))
	}
	for _, r := range []rune{0x10000, 0x40000, 0x80000, 0xC0000, 0x100000} {
		cases = append(cases, string(r))
	}
	return cases
}

func storedForm(value string) string {
	stored := domain.QueueSource{Kind: "playlist", PlaylistId: domain.PlaylistID(value)}.String()
	return strings.TrimSuffix(strings.TrimPrefix(stored, "playlist:"), ":")
}

func readableOverJSON(t *testing.T, value string) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %q: %v", value, err)
	}
	var out string
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal %s: %v", raw, err)
	}
	return out
}

func assertReadMatchesNetURL(t *testing.T, encoded string) {
	t.Helper()
	want, err := url.QueryUnescape(encoded)
	got := sourceRead(t, "search:"+encoded)
	if err != nil && got != nil {
		t.Fatalf("search:%s read as %+v, net/url rejects it: %v", encoded, got, err)
	}
	if err != nil {
		return
	}
	if got == nil || got.Query != readableOverJSON(t, want) {
		t.Fatalf("search:%s read as %+v, net/url decodes %q", encoded, got, want)
	}
}

func assertCodecMatchesNetURL(t *testing.T, value string) {
	t.Helper()
	if got, want := storedForm(value), url.QueryEscape(value); got != want {
		t.Fatalf("%q stored as %q, net/url escapes it to %q", value, got, want)
	}
	assertReadMatchesNetURL(t, value)
	assertReadMatchesNetURL(t, url.QueryEscape(value))
}

func TestQueueSourceCodecMatchesNetURLForEveryByteAndUTF8Lead(t *testing.T) {
	for _, value := range codecCases() {
		assertCodecMatchesNetURL(t, value)
	}
}

func FuzzQueueSourceCodecMatchesNetURL(f *testing.F) {
	for _, seed := range codecSeeds {
		f.Add(seed)
	}
	f.Fuzz(assertCodecMatchesNetURL)
}

var storedSources = map[string]domain.QueueSource{
	"playlist:7c9e6679-7425-40de-944b-e07fc1f90ae7:Road+trip": {Kind: "playlist", PlaylistId: "7c9e6679-7425-40de-944b-e07fc1f90ae7", Name: "Road trip"},
	"playlist:a%3Ab:Best+of%3A+2019":                          {Kind: "playlist", PlaylistId: "a:b", Name: "Best of: 2019"},
	"playlist:42:Caf%C3%A9+%E6%9D%B1%E4%BA%AC+%F0%9F%8E%B5":   {Kind: "playlist", PlaylistId: "42", Name: "Café 東京 🎵"},
	"search:sigur+r%C3%B3s":                                   {Kind: "search", Query: "sigur rós"},
	"search:AC%2FDC+%26+friends":                              {Kind: "search", Query: "AC/DC & friends"},
	"search:100%25+pure~":                                     {Kind: "search", Query: "100% pure~"},
}

func TestStoredSourceIdsStillReadAsTheSameSource(t *testing.T) {
	for stored, want := range storedSources {
		if got := sourceRead(t, stored); got == nil || *got != *dtoOf(want) {
			t.Errorf("stored source_id %q read as %+v, want %+v", stored, got, want)
		}
		if got := want.String(); got != stored {
			t.Errorf("%+v now stores as %q, existing rows hold %q", want, got, stored)
		}
	}
}

func roundTripsAs(source, want domain.QueueSource) bool {
	token, err := domain.FormatQueueSource(source, "")
	return err == nil && domain.ParseQueueSource(token) == want
}

func TestQueueSource_EveryNamedSourceRoundTrips(t *testing.T) {
	properties := map[string]any{
		"playlist": func(id, name string) bool {
			source := domain.QueueSource{Kind: domain.SourceKindPlaylist, PlaylistId: domain.PlaylistID(id), Name: name}
			if id == "" {
				return roundTripsAs(source, domain.QueueSource{})
			}
			return roundTripsAs(source, source)
		},
		"search": func(query string) bool {
			source := domain.QueueSource{Kind: domain.SourceKindSearch, Query: query}
			return roundTripsAs(source, source)
		},
	}
	for name, property := range properties {
		t.Run(name, func(t *testing.T) {
			config := &quick.Config{MaxCount: 2000, Rand: rand.New(rand.NewSource(1))}

			err := quick.Check(property, config)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func FuzzParseQueueSource(f *testing.F) {
	for _, token := range unreadableTokens {
		f.Add(token)
	}
	for token := range storedSources {
		f.Add(token)
	}
	for _, seed := range codecSeeds {
		f.Add("search:" + seed)
		f.Add("playlist:" + seed + ":" + seed)
	}
	f.Fuzz(func(t *testing.T, token string) {
		source := domain.ParseQueueSource(domain.SourceID(token))
		if source.IsZero() {
			return
		}

		formatted, err := domain.FormatQueueSource(source, "")
		if err != nil {
			t.Fatalf("%q parsed to %+v, which does not format: %v", token, source, err)
		}
		if again := domain.ParseQueueSource(formatted); again != source {
			t.Fatalf("%q parsed to %+v, formats to %q, which parses to %+v", token, source, formatted, again)
		}
	})
}

type noopRateLimitMetrics struct{}

func (noopRateLimitMetrics) QueueStateRateLimited() {}
