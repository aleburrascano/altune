package find

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
)

func TracksOf(slate Slate, limit int) []Result {
	return nil
}

func RecordingOf(result Result) music.RecordingIdentity {
	return music.RecordingIdentity{}
}

func FeaturedOf(slate Slate, artist, title string) []core.FeaturedArtist {
	return nil
}
