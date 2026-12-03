package domain

import (
	"time"
)

type DiscographyQuality struct {
	WindowDays   int
	GroupBy      string
	Cases        []DiscographyCase
	SuspectRate  float64
	LastSampleAt time.Time
}

type DiscographyCase struct {
	Artist                     string
	ArtistRef                  string
	Releases                   int
	SingleProvider             int
	SingleProviderUnidentified int
	ProviderCounts             map[string]int
	LastSeen                   time.Time
}
