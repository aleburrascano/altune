package unreleased

import "altune/api/search/internal/core"

type Date struct {
	Year  int
	Month int
	Day   int
}

func (d Date) String() string { return "" }

type Version struct {
	Title      string
	Label      string
	Quality    string
	OpenURL    string
	OpenHost   string
	AudioLinks []core.AudioLink
}

type Song struct {
	Genius       core.GeniusID
	Title        string
	GeniusURL    string
	CoverURL     string
	Released     Date
	Quality      string
	OffStreaming bool
	OpenURL      string
	OpenHost     string
	AudioLinks   []core.AudioLink
	HasMedia     bool
	Sheet        bool
	Versions     []Version
}

func (s Song) BestVersion() Version { return Version{} }
