package youtube_test

import (
	"altune/api/download/internal/adapters/youtube"
	"testing"
)

func TestIsMusic_OnlyYouTubesOwnMusicCategoryCounts(t *testing.T) {
	cases := []struct {
		categories []string
		want       bool
	}{
		{[]string{"Music"}, true},
		{[]string{"Entertainment", "Music"}, true},
		{[]string{"music"}, false},
		{[]string{"Entertainment"}, false},
		{nil, false},
	}
	for _, tc := range cases {
		if got := youtube.IsMusic(tc.categories); got != tc.want {
			t.Errorf("IsMusic(%q) = %v, want %v", tc.categories, got, tc.want)
		}
	}
}
