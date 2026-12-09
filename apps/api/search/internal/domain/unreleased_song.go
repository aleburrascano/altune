package domain

import (
	"fmt"
	"slices"
	"strings"
)

type AudioProvider string

const (
	AudioProviderSoundCloud = AudioProvider(ProviderSoundCloud)
	AudioProviderYouTube    = AudioProvider(ProviderYouTube)
)

type GeniusSongDetail struct {
	HasMedia        bool
	OnStreamingSite bool
	AlbumTitle      string
	AlbumCoverURL   string
	AudioLinks      []AudioLink
}

type UnreleasedSong struct {
	GeniusID     GeniusID
	Title        string
	CoverURL     string
	GeniusURL    string
	ReleaseDate  string
	HasMedia     *bool
	Quality      string
	TrackerKey   string
	AudioLinks   []AudioLink
	OffStreaming bool
	OpenURL      string
	OpenHost     string

	Versions []UnreleasedVersion
}

type UnreleasedVersion struct {
	Title      string
	Label      string
	Quality    string
	AudioLinks []AudioLink
	OpenURL    string
	OpenHost   string
}

var qualityLadder = []string{"low quality", "recording", "high quality", "cd quality", "lossless"}

func qualityRank(quality string) int {
	return slices.Index(qualityLadder, strings.ToLower(strings.TrimSpace(quality))) + 1
}

func (s UnreleasedSong) QualityRank() int {
	return qualityRank(s.Quality)
}

func versionNumber(label string) [2]int {
	var major, minor int
	if n, _ := fmt.Sscanf(label, "V%d.%d", &major, &minor); n == 0 {
		return [2]int{}
	}
	return [2]int{major, minor}
}

func laterVersion(a, b [2]int) bool {
	if a[0] != b[0] {
		return a[0] > b[0]
	}
	return a[1] > b[1]
}

func isBetterVersion(candidate, current UnreleasedVersion) bool {
	if cr, br := qualityRank(candidate.Quality), qualityRank(current.Quality); cr != br {
		return cr > br
	}
	return laterVersion(versionNumber(candidate.Label), versionNumber(current.Label))
}

func (s UnreleasedSong) BestVersion() UnreleasedVersion {
	best := s.Versions[0]
	for _, version := range s.Versions[1:] {
		if isBetterVersion(version, best) {
			best = version
		}
	}
	return best
}

func (s *UnreleasedSong) ApplyBestVersion() {
	best := s.BestVersion()
	hasMedia := len(best.AudioLinks) > 0
	s.Quality, s.AudioLinks, s.HasMedia = best.Quality, slices.Clone(best.AudioLinks), &hasMedia
	s.OpenURL, s.OpenHost = best.OpenURL, best.OpenHost
}
