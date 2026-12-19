package core_test

import (
	"altune/api/search/internal/core"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestFeaturedArtist_IdentityKey(t *testing.T) {
	tests := []struct {
		name string
		fa   core.FeaturedArtist
		want string
	}{
		{"mbid wins", core.FeaturedArtist{Name: "X", MBID: "abc", DeezerID: 9}, "mb:abc"},
		{"deezer id next", core.FeaturedArtist{Name: "X", DeezerID: 9}, "dz:9"},
		{"name last", core.FeaturedArtist{Name: "  Kendrick  Lamar "}, "name:kendrick lamar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fa.IdentityKey(); got != tt.want {
				t.Errorf("IdentityKey() = %q, want %q", got, tt.want)
			}
		})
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
			got := core.FeaturedFromText(tt.title, tt.subtitle)

			if len(got) != len(tt.wantNames) {
				t.Fatalf("got %d credits (%+v), want %d", len(got), got, len(tt.wantNames))
			}
			for i, want := range tt.wantNames {
				if got[i].Name != want {
					t.Errorf("credit[%d] = %q, want %q", i, got[i].Name, want)
				}
				if got[i].Role != core.RoleFeatured {
					t.Errorf("credit[%d].Role = %q, want %q", i, got[i].Role, core.RoleFeatured)
				}
			}
		})
	}
}

func TestNormalizeFeaturedName_IsIdempotent(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.String().Draw(t, "name")

		once := core.NormalizeFeaturedName(name)

		if twice := core.NormalizeFeaturedName(once); twice != once {
			t.Fatalf("NormalizeFeaturedName(%q) = %q, normalised again = %q", name, once, twice)
		}
	})
}

func TestNormalizeFeaturedName_LowercasingDoesNotLeaveAnUnnormalisedForm(t *testing.T) {
	t.Parallel()
	once := core.NormalizeFeaturedName("Ὰͅ")

	if twice := core.NormalizeFeaturedName(once); twice != once {
		t.Fatalf("normalised once = %q, normalised again = %q", once, twice)
	}
}

func TestNormalizeFeaturedName_IgnoresCaseOfPlainWords(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.StringMatching(`[A-Za-z]{1,12}( [A-Za-z]{1,12}){0,3}`).Draw(t, "name")

		if lower, upper := core.NormalizeFeaturedName(strings.ToLower(name)), core.NormalizeFeaturedName(strings.ToUpper(name)); lower != upper {
			t.Fatalf("case changed the key for %q: %q vs %q", name, lower, upper)
		}
	})
}
