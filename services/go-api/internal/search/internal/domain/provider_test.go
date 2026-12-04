package domain_test

import (
	"altune/go-api/internal/search/internal/domain"
	"encoding/json"
	"testing"

	"pgregory.net/rapid"
)

var persistedProviders = []struct {
	provider domain.Provider
	text     string
}{
	{domain.ProviderUnknown, "unknown"},
	{domain.ProviderDeezer, "deezer"},
	{domain.ProviderMusicBrainz, "musicbrainz"},
	{domain.ProviderSoundCloud, "soundcloud"},
	{domain.ProviderITunes, "itunes"},
	{domain.ProviderTheAudioDB, "theaudiodb"},
	{domain.ProviderDiscogs, "discogs"},
	{domain.ProviderYouTube, "youtube"},
	{domain.ProviderAppleMusic, "applemusic"},
	{domain.ProviderSpotify, "spotify"},
	{domain.ProviderWikidata, "wikidata"},
	{domain.ProviderCoverArtArchive, "coverartarchive"},
	{domain.ProviderFanart, "fanart"},
	{domain.ProviderGenius, "genius"},
	{domain.ProviderYTMusic, "ytmusic"},
}

var searchableProviders = []domain.Provider{
	domain.ProviderDeezer, domain.ProviderMusicBrainz, domain.ProviderSoundCloud, domain.ProviderITunes, domain.ProviderTheAudioDB,
	domain.ProviderDiscogs, domain.ProviderYouTube, domain.ProviderAppleMusic, domain.ProviderSpotify,
}

func TestProvider_PersistedTextForms(t *testing.T) {
	for _, tt := range persistedProviders {
		if got := tt.provider.String(); got != tt.text {
			t.Errorf("%q.String() = %q, want %q", tt.provider, got, tt.text)
		}
		if string(tt.provider) != tt.text {
			t.Errorf("Provider %q is stored as %q, want %q", tt.provider, string(tt.provider), tt.text)
		}
		encoded, err := json.Marshal(tt.provider)
		if err != nil || string(encoded) != `"`+tt.text+`"` {
			t.Errorf("json.Marshal(%q) = %s, %v, want %q", tt.provider, encoded, err, tt.text)
		}
	}
}

func TestParseProvider_AcceptsEveryKnownTextExceptUnknown(t *testing.T) {
	if got, err := domain.ParseProvider("unknown"); err == nil {
		t.Errorf("ParseProvider(unknown) = %q, want an error", got)
	}
	for _, tt := range persistedProviders {
		if tt.provider == domain.ProviderUnknown {
			continue
		}
		got, err := domain.ParseProvider(tt.text)
		if err != nil || got != tt.provider {
			t.Errorf("ParseProvider(%q) = (%q, %v), want %q", tt.text, got, err, tt.provider)
		}
	}
}

func TestParseProvider_RejectsUnknownText(t *testing.T) {
	for _, in := range []string{"", "napster", "Deezer", "caa", "4", "9"} {
		if got, err := domain.ParseProvider(in); err == nil {
			t.Errorf("ParseProvider(%q) = %q, want error", in, got)
		}
	}
}

func TestParseSearchProvider_AcceptsOnlySearchProviders(t *testing.T) {
	searchable := map[domain.Provider]bool{}
	for _, p := range searchableProviders {
		searchable[p] = true
	}
	for _, tt := range persistedProviders {
		got, err := domain.ParseSearchProvider(tt.text)
		if (err == nil) != searchable[tt.provider] {
			t.Errorf("ParseSearchProvider(%q) = (%q, %v), want accepted = %v", tt.text, got, err, searchable[tt.provider])
		}
		if err == nil && got != tt.provider {
			t.Errorf("ParseSearchProvider(%q) = %q, want %q", tt.text, got, tt.provider)
		}
		if tt.provider.Searchable() != searchable[tt.provider] {
			t.Errorf("%q.Searchable() = %v, want %v", tt.provider, tt.provider.Searchable(), searchable[tt.provider])
		}
	}
}

func TestProvider_EveryPersistedProviderIsClassified(t *testing.T) {
	if len(persistedProviders) != len(searchableProviders)+6 {
		t.Fatalf("pinned %d providers, want the %d searchable ones, unknown and 5 more", len(persistedProviders), len(searchableProviders))
	}
	for _, p := range searchableProviders {
		if !p.Searchable() {
			t.Errorf("%q.Searchable() = false, want true", p)
		}
	}
}

func TestProvider_ZeroValueIsNoProviderAndIsNeverSearchable(t *testing.T) {
	var zero domain.Provider
	if zero.String() != "" || zero.Searchable() || zero == domain.ProviderUnknown {
		t.Errorf("zero provider = %q, searchable %v, want empty, not searchable and distinct from unknown", zero, zero.Searchable())
	}
}

func TestProvider_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want domain.Provider
	}{
		{"known", `"deezer"`, domain.ProviderDeezer},
		{"every non-search key", `"wikidata"`, domain.ProviderWikidata},
		{"explicit unknown", `"unknown"`, domain.ProviderUnknown},
		{"retired provider", `"lastfm"`, domain.ProviderUnknown},
		{"wrong case", `"Deezer"`, domain.ProviderUnknown},
		{"absent stays absent", `""`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got domain.Provider
			if err := json.Unmarshal([]byte(tt.in), &got); err != nil {
				t.Fatalf("Unmarshal(%s) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Unmarshal(%s) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestProvider_UnmarshalJSONRefusesAnIntegerFromTheOldEncoding(t *testing.T) {
	var got domain.Provider
	if err := json.Unmarshal([]byte(`11`), &got); err == nil {
		t.Errorf("Unmarshal(11) = %q, want an error, so an old cached integer is a miss and never a provider", got)
	}
}

func TestProvider_MapKeysKeepTheirTextWhenStored(t *testing.T) {
	var xref map[domain.Provider]string
	if err := json.Unmarshal([]byte(`{"deezer":"1","caa":"2"}`), &xref); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if xref[domain.ProviderDeezer] != "1" || xref["caa"] != "2" || len(xref) != 2 {
		t.Errorf("xref = %v, want both keys kept as written", xref)
	}
}

func TestProvider_RoundTripsThroughJSON(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		raw := rapid.OneOf(rapid.String(), rapid.SampledFrom(persistedTexts())).Draw(t, "raw")
		encoded, err := json.Marshal(raw)
		if err != nil {
			t.Fatalf("Marshal(%q): %v", raw, err)
		}
		var first domain.Provider
		if err := json.Unmarshal(encoded, &first); err != nil {
			t.Fatalf("Unmarshal(%s): %v", encoded, err)
		}
		again, err := json.Marshal(first)
		if err != nil {
			t.Fatalf("Marshal(%q): %v", first, err)
		}
		var second domain.Provider
		if err := json.Unmarshal(again, &second); err != nil || second != first {
			t.Fatalf("decoded %q, then %q (%v): a decoded provider must decode to itself", first, second, err)
		}
	})
}

func persistedTexts() []string {
	texts := make([]string, len(persistedProviders))
	for i, tt := range persistedProviders {
		texts[i] = tt.text
	}
	return texts
}
