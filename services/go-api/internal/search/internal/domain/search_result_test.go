package domain_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"encoding/json"
	"reflect"
	"testing"
)

func TestNewProviderResult(t *testing.T) {
	source := domain.ProviderLink{Provider: domain.ProviderDeezer, ExternalID: "123", URL: "https://deezer.com/track/123"}
	r := domain.NewProviderResult(domain.ResultKindTrack, "HUMBLE.", "Kendrick Lamar", "https://img/x.jpg", source, domain.Extras{})

	if r.Kind != domain.ResultKindTrack {
		t.Errorf("Kind = %v, want %v", r.Kind, domain.ResultKindTrack)
	}
	if r.Title != "HUMBLE." || r.Subtitle != "Kendrick Lamar" || r.ImageURL != "https://img/x.jpg" {
		t.Errorf("fields not carried: %+v", r)
	}
	if r.Confidence != domain.ConfidenceLow {
		t.Errorf("Confidence = %v, want ConfidenceLow (single-source default)", r.Confidence)
	}
	if len(r.Sources) != 1 || r.Sources[0] != source {
		t.Errorf("Sources = %+v, want exactly [%+v]", r.Sources, source)
	}
}

func TestNewProviderResult_KeepsProvidedExtras(t *testing.T) {
	extras := domain.Extras{PreviewURL: "https://cdn/p.mp3"}
	r := domain.NewProviderResult(domain.ResultKindAlbum, "DAMN.", "Kendrick Lamar", "", domain.ProviderLink{Provider: domain.ProviderITunes}, extras)

	if r.Extras.PreviewURL != "https://cdn/p.mp3" {
		t.Errorf("provided extras must be kept, got %+v", r.Extras)
	}
}

func TestResultSignature(t *testing.T) {
	tests := []struct {
		name string
		r    domain.SearchResult
		want string
	}{
		{
			name: "track with subtitle",
			r:    memory.NewResult(domain.ResultKindTrack, "HUMBLE.", memory.WithSubtitle("Kendrick Lamar")),
			want: "track|humble|kendrick lamar",
		},
		{
			name: "artist with empty subtitle keeps trailing separator",
			r:    memory.NewResult(domain.ResultKindArtist, "Drake"),
			want: "artist|drake|",
		},
		{
			name: "unicode normalization strips diacritics",
			r:    memory.NewResult(domain.ResultKindTrack, "Déjà Vu", memory.WithSubtitle("Beyoncé")),
			want: "track|deja vu|beyonce",
		},
		{
			name: "bracketed feat segment dropped, ampersand expanded",
			r:    memory.NewResult(domain.ResultKindTrack, "One Dance (feat. Wizkid & Kyla)", memory.WithSubtitle("Drake")),
			want: "track|one dance|drake",
		},
		{
			name: "zero-value kind uses the unknown prefix",
			r:    memory.NewResult(0, "X"),
			want: "unknown|x|",
		},
		{
			name: "fully empty result",
			r:    memory.NewResult(0, ""),
			want: "unknown||",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := domain.ResultSignature(tt.r)
			if got != tt.want {
				t.Errorf("ResultSignature() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResultSignature_KindDisambiguates(t *testing.T) {
	album := memory.NewResult(domain.ResultKindAlbum, "DAMN.", memory.WithSubtitle("Kendrick Lamar"))
	track := memory.NewResult(domain.ResultKindTrack, "DAMN.", memory.WithSubtitle("Kendrick Lamar"))
	if domain.ResultSignature(album) == domain.ResultSignature(track) {
		t.Errorf("album and track signatures must differ, both = %q", domain.ResultSignature(album))
	}
}

func TestResultSignature_CaseAndSpacingStable(t *testing.T) {
	a := memory.NewResult(domain.ResultKindTrack, "Sicko  Mode", memory.WithSubtitle("TRAVIS SCOTT"))
	b := memory.NewResult(domain.ResultKindTrack, "SICKO MODE", memory.WithSubtitle("Travis Scott"))
	if domain.ResultSignature(a) != domain.ResultSignature(b) {
		t.Errorf("signatures must match: %q vs %q", domain.ResultSignature(a), domain.ResultSignature(b))
	}
}

func TestSignatureOf(t *testing.T) {
	derived := memory.NewResult(domain.ResultKindTrack, "Hello", memory.WithSubtitle("Adele"))
	stamped := derived
	stamped.Signature = "stamped-wins"
	if got := domain.SignatureOf(stamped); got != "stamped-wins" {
		t.Errorf("SignatureOf(stamped) = %q, want the stamped value", got)
	}
	if got, want := domain.SignatureOf(derived), domain.ResultSignature(derived); got != want {
		t.Errorf("SignatureOf(unstamped) = %q, want derived %q", got, want)
	}
}

func TestNewProviderResult_BlanksUnsafeImageURL(t *testing.T) {
	source := domain.ProviderLink{Provider: domain.ProviderDeezer, ExternalID: "1"}
	cases := map[string]string{
		"http":       "http://img.example/a.jpg",
		"javascript": "javascript:alert(1)",
		"data":       "data:image/png;base64,AAAA",
		"no host":    "https:///a.jpg",
		"unparsable": "https://a b\x7f/",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			r := domain.NewProviderResult(domain.ResultKindTrack, "T", "S", raw, source, domain.Extras{})
			if r.ImageURL != "" {
				t.Errorf("ImageURL = %q, want empty", r.ImageURL)
			}
		})
	}
}

func TestSafeImageURL(t *testing.T) {
	allowed := []string{
		"https://img.example/a.jpg",
		"https://img.example/a.jpg?w=300#x",
		"HTTPS://img.example/a.jpg",
		"https://img.example:8443/a.jpg",
	}
	for _, raw := range allowed {
		t.Run("allowed "+raw, func(t *testing.T) {
			if got := domain.SafeImageURL(raw); got != raw {
				t.Errorf("SafeImageURL(%q) = %q, want it unchanged", raw, got)
			}
		})
	}

	refused := map[string]string{
		"empty":           "",
		"scheme only":     "https://",
		"scheme-relative": "//img.example/a.jpg",
		"opaque":          "https:img.example/a.jpg",
		"ftp":             "ftp://img.example/a.jpg",
		"httpss":          "httpss://img.example/a.jpg",
		"leading space":   " https://img.example/a.jpg",
		"http":            "http://img.example/a.jpg",
	}
	for name, raw := range refused {
		t.Run("refused "+name, func(t *testing.T) {
			if got := domain.SafeImageURL(raw); got != "" {
				t.Errorf("SafeImageURL(%q) = %q, want empty", raw, got)
			}
		})
	}
}

func TestNewProviderResult_KeepsHTTPSImageURLAndDoesNotLeakAcrossCalls(t *testing.T) {
	source := domain.ProviderLink{Provider: domain.ProviderDeezer, ExternalID: "1"}

	valid := domain.NewProviderResult(domain.ResultKindTrack, "T", "S", "https://img.example/a.jpg", source, domain.Extras{})
	if valid.ImageURL != "https://img.example/a.jpg" {
		t.Errorf("ImageURL = %q, want the https URL unchanged", valid.ImageURL)
	}

	unsafe := domain.NewProviderResult(domain.ResultKindTrack, "T", "S", "http://img.example/a.jpg", source, domain.Extras{})
	if unsafe.ImageURL != "" {
		t.Errorf("ImageURL = %q, want empty after an earlier valid call", unsafe.ImageURL)
	}
}

func TestExtras_WithResultCarriesAKnownNotExplicit(t *testing.T) {
	tests := []struct {
		name     string
		explicit *bool
		want     string
	}{
		{"known not explicit", domain.BoolPtr(false), `{"explicit":false}`},
		{"known explicit", domain.BoolPtr(true), `{"explicit":true}`},
		{"unknown", nil, `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extras := domain.Extras{}.WithResult(memory.NewResult(0, "", memory.WithExplicit(tt.explicit)))

			body, err := json.Marshal(extras)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(body) != tt.want {
				t.Errorf("extras = %s, want %s", body, tt.want)
			}
		})
	}
}

func TestExtras_WithResultLeavesTheOriginalUntouched(t *testing.T) {
	original := domain.Extras{Genre: "rap"}

	changed := original.WithResult(memory.NewResult(0, "", memory.WithISRCCode("GBARL1600460")))

	if original.ISRC != "" {
		t.Errorf("original ISRC = %q, want it untouched", original.ISRC)
	}
	if changed.ISRC != "GBARL1600460" || changed.Genre != "rap" {
		t.Errorf("copy = %+v, want the ISRC added and the genre kept", changed)
	}
}

func TestExtras_OrKeepsTheReceiversValuesAndFillsTheRest(t *testing.T) {
	canonical := domain.Extras{Genre: "rap"}
	other := domain.Extras{Genre: "pop", Album: "DAMN.", TopPick: true}

	got := canonical.Or(other)

	want := domain.Extras{Genre: "rap", Album: "DAMN.", TopPick: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Or = %+v, want %+v", got, want)
	}
}
