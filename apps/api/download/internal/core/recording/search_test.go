package recording_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/recording"
	"altune/api/shared/music"
	"slices"
	"testing"
)

func TestFromSearch_AnotherVersionIsNotTheSavedSong(t *testing.T) {
	acoustic := music.RecordingIdentity{Title: "Take On Me (2017 Acoustic)", Artist: "a-ha", ISRC: "DEUM71724939", RecordingMBID: "acoustic-mbid"}
	studio := music.RecordingIdentity{Title: "Take on Me", Artist: "a-ha", ISRC: "USWB19901214", RecordingMBID: "studio-mbid"}
	takeOnMe := music.RecordingIdentity{Title: "Take on Me", Artist: "a-ha"}

	if got := recording.FromSearch([]music.RecordingIdentity{acoustic, studio}, takeOnMe); got.ISRC != "USWB19901214" || got.MBID != "studio-mbid" {
		t.Fatalf("picked %+v, want the studio recording", got)
	}
	if got := recording.FromSearch([]music.RecordingIdentity{acoustic}, takeOnMe); !got.IsZero() {
		t.Fatalf("picked %+v for a plain title, want no recording rather than the acoustic one", got)
	}
}

func TestFromSearch_AnArtistOfSymbolsAloneMatchesTheTitleWhoeverIsCredited(t *testing.T) {
	hits := []music.RecordingIdentity{{Title: "Me and Giuliani Down by the School Yard", Artist: "Chk Chk Chk", RecordingMBID: "chk-mbid"}}

	got := recording.FromSearch(hits, music.RecordingIdentity{Title: "Me and Giuliani Down by the School Yard", Artist: "!!!"})

	if got.MBID != "chk-mbid" {
		t.Errorf("picked %+v; want the title match, since the artist normalizes to nothing", got)
	}
}

func TestFromSearch_AQueryWithoutAnISRCNeverMatchesAHitThatAlsoLacksOne(t *testing.T) {
	hits := []music.RecordingIdentity{
		{Title: "Another Song", Artist: "Someone Else", RecordingMBID: "wrong-mbid"},
		{Title: "Drinking in L.A.", Artist: "Bran Van 3000", RecordingMBID: "right-mbid"},
	}

	got := recording.FromSearch(hits, music.RecordingIdentity{Title: "Drinking in L.A.", Artist: "Bran Van 3000"})

	if got.MBID != "right-mbid" {
		t.Errorf("picked %+v; want the title and artist match, not the first hit that has no ISRC", got)
	}
}

func TestFromSearch_TakesTheHitsISRCMBIDLengthAndNamedSources(t *testing.T) {
	keep := music.ProviderRef{Provider: "named-source", ExternalID: "3135556", URL: "https://example.com/track/3135556"}
	hit := music.RecordingIdentity{
		Title: "Boys Don't Cry", Artist: "The Cure", ISRC: "GBAAA8000001", RecordingMBID: "studio-mbid", DurationSeconds: 157,
		Sources: []music.ProviderRef{{Provider: "unnamed-source"}, keep},
	}

	got := recording.FromSearch([]music.RecordingIdentity{hit}, music.RecordingIdentity{Title: "Boys Don't Cry", Artist: "The Cure"})

	wantSources := []core.ProviderRef{{Provider: "named-source", ExternalID: "3135556", URL: keep.URL}}
	if got.ISRC != "GBAAA8000001" || got.MBID != "studio-mbid" || got.Duration != music.KnownTrackLength(157) {
		t.Errorf("picked %+v, want the hit's ISRC, MBID and 157s", got)
	}
	if !slices.Equal(got.Sources, wantSources) {
		t.Errorf("sources %+v; want only the source that names its external id", got.Sources)
	}
}

func TestFromSearch_WhatTheSavedTrackKnowsPicksBetweenEqualTitleAndArtistHits(t *testing.T) {
	yes, no := true, false
	cases := []struct {
		name  string
		hits  []music.RecordingIdentity
		query music.RecordingIdentity
		want  core.MBID
	}{
		{
			name: "the album",
			hits: []music.RecordingIdentity{
				{Title: "Circles", Artist: "Post Malone", Album: "Circles", RecordingMBID: "single-mbid"},
				{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", RecordingMBID: "album-mbid"},
			},
			query: music.RecordingIdentity{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding"},
			want:  "album-mbid",
		},
		{
			name: "the explicit flag",
			hits: []music.RecordingIdentity{
				{Title: "Song", Artist: "Artist", Explicit: &no, RecordingMBID: "clean-mbid"},
				{Title: "Song", Artist: "Artist", Explicit: &yes, RecordingMBID: "explicit-mbid"},
			},
			query: music.RecordingIdentity{Title: "Song", Artist: "Artist", Explicit: &yes},
			want:  "explicit-mbid",
		},
		{
			name: "the track number whatever the disc",
			hits: []music.RecordingIdentity{
				{Title: "Song", Artist: "Artist", Position: music.TrackPosition{Disc: 1, Track: 9}, RecordingMBID: "track-9"},
				{Title: "Song", Artist: "Artist", Position: music.TrackPosition{Disc: 1, Track: 3}, RecordingMBID: "track-3"},
			},
			query: music.RecordingIdentity{Title: "Song", Artist: "Artist", Position: music.TrackPosition{Track: 3}},
			want:  "track-3",
		},
		{
			name: "the release year",
			hits: []music.RecordingIdentity{
				{Title: "Song", Artist: "Artist", Year: 2001, RecordingMBID: "original-mbid"},
				{Title: "Song", Artist: "Artist", Year: 2019, RecordingMBID: "reissue-mbid"},
			},
			query: music.RecordingIdentity{Title: "Song", Artist: "Artist", Year: 2019},
			want:  "reissue-mbid",
		},
		{
			name: "nothing extra takes the first equal hit",
			hits: []music.RecordingIdentity{
				{Title: "Song", Artist: "Artist", Album: "A", RecordingMBID: "first-mbid"},
				{Title: "Song", Artist: "Artist", Album: "B", RecordingMBID: "second-mbid"},
			},
			query: music.RecordingIdentity{Title: "Song", Artist: "Artist"},
			want:  "first-mbid",
		},
		{
			name: "the ISRC in any letter case",
			hits: []music.RecordingIdentity{
				{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", RecordingMBID: "album-mbid"},
				{Title: "Circles", Artist: "Post Malone", Album: "Other", ISRC: "USUM71915000", RecordingMBID: "isrc-mbid"},
			},
			query: music.RecordingIdentity{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "usum71915000"},
			want:  "isrc-mbid",
		},
		{
			name: "the ISRC still beats an album match",
			hits: []music.RecordingIdentity{
				{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", RecordingMBID: "album-mbid"},
				{Title: "Circles", Artist: "Post Malone", Album: "Other", ISRC: "USUM71915000", RecordingMBID: "isrc-mbid"},
			},
			query: music.RecordingIdentity{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "USUM71915000"},
			want:  "isrc-mbid",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := recording.FromSearch(tc.hits, tc.query)

			if got.MBID != tc.want {
				t.Errorf("picked %q, want %q", got.MBID, tc.want)
			}
		})
	}
}
