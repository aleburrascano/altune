package matching_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"testing"
)

func TestChannelClassOf_ArtTrackIsTrustedOnlyWhenItsArtistsCreditTheTrackArtist(t *testing.T) {
	artTrack := func(artists ...string) core.AudioCandidate {
		return downloadtest.Candidate("", downloadtest.WithKind(core.KindOfficialAudio), downloadtest.WithArtists(artists))
	}
	tests := []struct {
		name      string
		artist    string
		candidate core.AudioCandidate
		want      string
	}{
		{"credited art track counts as topic", "ezcodylee", artTrack("ezcodylee"), matching.ChannelOfficial},
		{"credit matches through normalisation", "ASAP Rocky", artTrack("A$AP Rocky"), matching.ChannelOfficial},
		{"other artist's art track is untrusted", "ezcodylee", artTrack("Someone Else"), matching.ChannelOther},
		{"art track without credits is untrusted", "ezcodylee", artTrack(), matching.ChannelOther},
		{"upload on a topic channel is topic", "ezcodylee", downloadtest.Candidate("", downloadtest.WithChannel("ezcodylee - Topic")), matching.ChannelOfficial},
	}
	for _, tt := range tests {
		if got := matching.ChannelClassOf(tt.artist, tt.candidate); got != tt.want {
			t.Errorf("%s: ChannelClassOf = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestChannelClassOf_TheCatalogPinIsTrusted(t *testing.T) {
	pin := downloadtest.Candidate(
		"",
		downloadtest.WithKind(core.KindCatalogPin),
		downloadtest.WithArtists([]string{"Sophie Ellis-Bextor"}),
	)
	if got := matching.ChannelClassOf("Sophie Ellis-Bextor", pin); got != matching.ChannelOfficial {
		t.Errorf("ChannelClassOf = %q, want the user's own pick trusted as %q", got, matching.ChannelOfficial)
	}
	pin.Title, pin.Channel = "Murder On The Dancefloor", "someone-else"
	if got := evaluation(t, song("Murder On The Dancefloor", "Sophie Ellis-Bextor", 230), pin)["artist_match"]; got != true {
		t.Errorf("artist_match = %v, want the user's own pick matched for a channel that does not name the artist", got)
	}
}

func TestChannelClassOf_APinnedVideoIsTrustedByItsCredits(t *testing.T) {
	pinned := func(artists ...string) core.AudioCandidate {
		return downloadtest.Candidate("", downloadtest.WithKind(core.KindPinnedVideo), downloadtest.WithArtists(artists))
	}
	tests := []struct {
		name      string
		artist    string
		candidate core.AudioCandidate
		want      string
	}{
		{"credited pinned video counts as topic", "slayr", pinned("slayr"), matching.ChannelOfficial},
		{"credit matches through normalisation", "ASAP Rocky", pinned("A$AP Rocky"), matching.ChannelOfficial},
		{"other artist's pinned video is untrusted", "slayr", pinned("Someone Else"), matching.ChannelOther},
		{"pinned video without credits is untrusted", "slayr", pinned(), matching.ChannelOther},
		{"upload crediting the artist stays untrusted", "slayr", downloadtest.Candidate(
			"",
			downloadtest.WithKind(core.KindUpload),
			downloadtest.WithArtists([]string{"slayr"}),
		), matching.ChannelOther},
	}
	for _, tt := range tests {
		if got := matching.ChannelClassOf(tt.artist, tt.candidate); got != tt.want {
			t.Errorf("%s: ChannelClassOf = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestChannelClassOf_ATopicChannelMustBeTheTracksArtist(t *testing.T) {
	upload := func(channel string) core.AudioCandidate {
		return downloadtest.Candidate("", downloadtest.WithChannel(channel), downloadtest.WithKind(core.KindUpload))
	}
	tests := []struct {
		name      string
		artist    string
		candidate core.AudioCandidate
		want      string
	}{
		{"the artist's own topic channel is topic", "Cutting Crew", upload("Cutting Crew - Topic"), matching.ChannelOfficial},
		{"topic channel matches through normalisation", "ASAP Rocky", upload("A$AP Rocky - Topic"), matching.ChannelOfficial},
		{"a karaoke topic channel is untrusted", "Cutting Crew", upload("Karaoke Hits - Topic"), matching.ChannelOther},
		{"a namesake topic channel is untrusted", "Che", upload("Chechive - Topic"), matching.ChannelOther},
		{"a substring namesake channel is untrusted", "Eve", upload("Steve Lacy"), matching.ChannelOther},
		{"the artist's own channel is artist", "Cutting Crew", upload("Cutting Crew"), matching.ChannelArtist},
		{"the artist's VEVO channel is artist", "The Weeknd", upload("TheWeekndVEVO"), matching.ChannelArtist},
		{"the artist's official channel is artist", "Eve", upload("Eve Official"), matching.ChannelArtist},
	}
	for _, tt := range tests {
		if got := matching.ChannelClassOf(tt.artist, tt.candidate); got != tt.want {
			t.Errorf("%s: ChannelClassOf = %q, want %q", tt.name, got, tt.want)
		}
	}
	steve := downloadtest.Candidate(
		"",
		downloadtest.WithTitle("Eve - Song"),
		downloadtest.WithChannel("Steve Lacy"),
		downloadtest.WithKind(core.KindUpload),
	)
	if got := evaluation(t, song("Song", "Eve", 200), steve)["artist_match"]; got != false {
		t.Errorf("artist_match for Eve on Steve Lacy's channel = %v, want a whole-name comparison", got)
	}
}

func TestChannelClassOf_AnyCreditedArtistOwnsTheTopicChannel(t *testing.T) {
	upload := func(channel string) core.AudioCandidate {
		return downloadtest.Candidate("", downloadtest.WithChannel(channel), downloadtest.WithKind(core.KindUpload))
	}
	tests := []struct {
		name      string
		artist    string
		candidate core.AudioCandidate
		want      string
	}{
		{"first of a featuring credit", "Usher featuring Pitbull", upload("Usher - Topic"), matching.ChannelOfficial},
		{"second of a featuring credit", "Usher featuring Pitbull", upload("Pitbull - Topic"), matching.ChannelOfficial},
		{"first of an ampersand credit", "Fatt Smaxk & Playboi Carti", upload("Fatt Smaxk - Topic"), matching.ChannelOfficial},
		{"the duo's whole name", "Nico & Vinz", upload("Nico & Vinz - Topic"), matching.ChannelOfficial},
		{"a comma credit", "Earth, Wind & Fire", upload("Earth, Wind & Fire - Topic"), matching.ChannelOfficial},
		{"first credited artist's own channel", "Usher featuring Pitbull", upload("Usher"), matching.ChannelArtist},
		{"a karaoke topic channel stays untrusted", "Usher featuring Pitbull", upload("Karaoke Hits - Topic"), matching.ChannelOther},
		{"a namesake topic channel stays untrusted", "Fatt Smaxk & Playboi Carti", upload("Chechive - Topic"), matching.ChannelOther},
		{"another artist's topic channel stays untrusted", "Usher featuring Pitbull", upload("DJ's United - Topic"), matching.ChannelOther},
	}
	for _, tt := range tests {
		if got := matching.ChannelClassOf(tt.artist, tt.candidate); got != tt.want {
			t.Errorf("%s: ChannelClassOf = %q, want %q", tt.name, got, tt.want)
		}
	}
}
