package unreleased

import (
	"altune/api/search/internal/core"
	"slices"
)

type AudioProvider string

const (
	AudioProviderSoundCloud = AudioProvider(core.ProviderSoundCloud)
	AudioProviderYouTube    = AudioProvider(core.ProviderYouTube)
)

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
