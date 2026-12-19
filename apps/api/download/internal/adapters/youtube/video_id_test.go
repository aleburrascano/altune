package youtube_test

import (
	"altune/api/download/internal/adapters/youtube"
	"testing"
)

func TestVideoID_IsValidAtExactlyElevenURLSafeCharacters(t *testing.T) {
	cases := []struct {
		id   youtube.VideoID
		want bool
	}{
		{"dQw4w9WgXcQ", true},
		{"a_b-C_d-E_f", true},
		{"", false},
		{"dQw4w9WgXc", false},
		{"dQw4w9WgXcQQ", false},
		{"dQw4w9WgXc!", false},
		{"dQw4w9WgXc\n", false},
	}
	for _, tc := range cases {
		if got := tc.id.IsValid(); got != tc.want {
			t.Fatalf("VideoID(%q).IsValid() = %v, want %v", tc.id, got, tc.want)
		}
	}
}
