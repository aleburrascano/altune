package domain_test

import (
	"altune/go-api/internal/search/internal/domain"
	"encoding/json"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestFeaturedArtist_IdentityKey(t *testing.T) {
	tests := []struct {
		name string
		fa   domain.FeaturedArtist
		want string
	}{
		{"mbid wins", domain.FeaturedArtist{Name: "X", MBID: "abc", DeezerID: 9}, "mb:abc"},
		{"deezer id next", domain.FeaturedArtist{Name: "X", DeezerID: 9}, "dz:9"},
		{"name last", domain.FeaturedArtist{Name: "  Kendrick  Lamar "}, "name:kendrick lamar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fa.IdentityKey(); got != tt.want {
				t.Errorf("IdentityKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFeaturedArtist_JSONRoundTrip(t *testing.T) {
	in := domain.FeaturedArtist{Name: "SZA", MBID: "mb-1", DeezerID: 42, Role: domain.RoleFeatured}
	body, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got domain.FeaturedArtist
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got != in {
		t.Errorf("round trip = %+v, want %+v", got, in)
	}
}

func TestFeaturedArtist_JSONKeysAreTheOnesTheClientReads(t *testing.T) {
	full := domain.FeaturedArtist{Name: "Guest", MBID: "6b1c1b3e-0000-4000-8000-000000000001", DeezerID: 42, Role: domain.RoleFeatured}
	body, err := json.Marshal(full)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"deezer_id":42,"mbid":"6b1c1b3e-0000-4000-8000-000000000001","name":"Guest","role":"featured"}`
	if string(body) != want {
		t.Errorf("wire = %s, want %s", body, want)
	}
}

func TestFeaturedArtist_JSONOmitsEmptyIDs(t *testing.T) {
	body, err := json.Marshal(domain.FeaturedArtist{Name: "X", Role: domain.RoleFeatured})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(body), "mbid") || strings.Contains(string(body), "deezer_id") {
		t.Errorf("empty ids must be omitted, got %s", body)
	}
}

func TestFeaturedFromText(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		subtitle  string
		wantNames []string
	}{
		{"parenthesised feat", "Sicko Mode (feat. Drake)", "Travis Scott", []string{"Drake"}},
		{"bare ft", "Jumpman ft. Future", "Drake", []string{"Future"}},
		{"multiple guests", "Track (with Ken Carson, Playboi Carti)", "Destroy Lonely", []string{"Ken Carson", "Playboi Carti"}},
		{"falls through to subtitle", "Plain Title", "Artist feat. Guest", []string{"Guest"}},
		{"no credit", "Plain Title", "Artist", nil},
		{"with inside a word", "Left Hand Free", "Alt-J", nil},
		{"with opens a plain title", "Stay With Me", "Sam Smith", nil},
		{"with or without", "With or Without You", "U2", nil},
		{"ampersand splits", "Song (feat. Jay-Z & Kanye West)", "A", []string{"Jay-Z", "Kanye West"}},
		{"dash tail credit", "Song - with Drake", "A", []string{"Drake"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.FeaturedFromText(tt.title, tt.subtitle)

			if len(got) != len(tt.wantNames) {
				t.Fatalf("got %d credits (%+v), want %d", len(got), got, len(tt.wantNames))
			}
			for i, want := range tt.wantNames {
				if got[i].Name != want {
					t.Errorf("credit[%d] = %q, want %q", i, got[i].Name, want)
				}
				if got[i].Role != domain.RoleFeatured {
					t.Errorf("credit[%d].Role = %q, want %q", i, got[i].Role, domain.RoleFeatured)
				}
			}
		})
	}
}

func TestNormalizeFeaturedName_IsIdempotent(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.String().Draw(t, "name")

		once := domain.NormalizeFeaturedName(name)

		if twice := domain.NormalizeFeaturedName(once); twice != once {
			t.Fatalf("NormalizeFeaturedName(%q) = %q, normalised again = %q", name, once, twice)
		}
	})
}

func TestNormalizeFeaturedName_LowercasingDoesNotLeaveAnUnnormalisedForm(t *testing.T) {
	t.Parallel()
	once := domain.NormalizeFeaturedName("Ὰͅ")

	if twice := domain.NormalizeFeaturedName(once); twice != once {
		t.Fatalf("normalised once = %q, normalised again = %q", once, twice)
	}
}

func TestNormalizeFeaturedName_IgnoresCaseOfPlainWords(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.StringMatching(`[A-Za-z]{1,12}( [A-Za-z]{1,12}){0,3}`).Draw(t, "name")

		if lower, upper := domain.NormalizeFeaturedName(strings.ToLower(name)), domain.NormalizeFeaturedName(strings.ToUpper(name)); lower != upper {
			t.Fatalf("case changed the key for %q: %q vs %q", name, lower, upper)
		}
	})
}
