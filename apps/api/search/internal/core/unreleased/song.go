package unreleased

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Date struct {
	Year  int
	Month int
	Day   int
}

func (d Date) String() string {
	switch {
	case d.Year <= 0:
		return ""
	case d.Month <= 0:
		return fmt.Sprintf("%04d", d.Year)
	case d.Day <= 0:
		return fmt.Sprintf("%04d-%02d", d.Year, d.Month)
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

type Version struct {
	Title      string
	Label      string
	Quality    string
	OpenURL    string
	OpenHost   string
	AudioLinks []AudioLink
}

type Song struct {
	Genius       GeniusID
	Title        string
	GeniusURL    string
	CoverURL     string
	Released     Date
	Quality      string
	OffStreaming bool
	OpenURL      string
	OpenHost     string
	AudioLinks   []AudioLink
	HasMedia     bool
	Sheet        bool
	Versions     []Version
}

func (s Song) BestVersion() Version {
	if len(s.Versions) == 0 {
		return Version{Title: s.Title, Quality: s.Quality, OpenURL: s.OpenURL, OpenHost: s.OpenHost, AudioLinks: s.AudioLinks}
	}
	best := s.Versions[0]
	for _, v := range s.Versions[1:] {
		if better(v, best) {
			best = v
		}
	}
	return best
}

func (s Song) withBestVersion() Song {
	best := s.BestVersion()
	s.Quality, s.AudioLinks = best.Quality, slices.Clone(best.AudioLinks)
	s.OpenURL, s.OpenHost = best.OpenURL, best.OpenHost
	s.HasMedia = s.HasMedia || len(s.AudioLinks) > 0
	return s
}

func (s Song) filledFromBestVersion() Song {
	best := s.BestVersion()
	s.Quality = cmp.Or(s.Quality, best.Quality)
	if len(s.AudioLinks) == 0 {
		s.AudioLinks = slices.Clone(best.AudioLinks)
	}
	if s.OpenURL == "" {
		s.OpenURL, s.OpenHost = best.OpenURL, best.OpenHost
	}
	s.HasMedia = s.HasMedia || len(s.AudioLinks) > 0
	return s
}

var qualityLadder = []string{"low quality", "recording", "high quality", "cd quality", "lossless"}

func qualityRank(quality string) int {
	return slices.Index(qualityLadder, strings.ToLower(strings.TrimSpace(quality))) + 1
}

func versionNumber(label string) [2]int {
	var major, minor int
	if n, _ := fmt.Sscanf(label, "V%d.%d", &major, &minor); n == 0 {
		return [2]int{}
	}
	return [2]int{major, minor}
}

func better(candidate, current Version) bool {
	if c, b := qualityRank(candidate.Quality), qualityRank(current.Quality); c != b {
		return c > b
	}
	return laterVersion(versionNumber(candidate.Label), versionNumber(current.Label))
}

func laterVersion(a, b [2]int) bool {
	if a[0] != b[0] {
		return a[0] > b[0]
	}
	return a[1] > b[1]
}
