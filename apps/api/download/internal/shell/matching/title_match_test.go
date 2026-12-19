package matching_test

import (
	"altune/api/download/internal/shell/matching"
	"testing"
)

func artTrack(id string, track matching.TitleCandidate) matching.TitleCandidate {
	track.URL, track.Kind = "https://music.youtube.com/watch?v="+id, matching.TitleOfficialAudio
	return track
}

type realCase struct {
	target  matching.TitleTarget
	results []matching.TitleCandidate
	wantURL string
}

func realLibraryCases() map[string]realCase {
	return map[string]realCase{
		"Human: the album cut, not the 2003 remaster or the extended version": {
			target: matching.TitleTarget{Title: "Human", Artist: "The Human League", Album: "Crash"},
			results: []matching.TitleCandidate{
				artTrack("a", matching.TitleCandidate{Title: "Human", Artists: []string{"The Human League"}, Album: "Crash", LengthSeconds: 266}),
				artTrack("b", matching.TitleCandidate{Title: "Human (Remastered 2003)", Artists: []string{"The Human League"}, Album: "The Very Best Of The Human League", LengthSeconds: 230}),
				artTrack("c", matching.TitleCandidate{Title: "Human (Extended Version)", Artists: []string{"The Human League"}, Album: "Crash", LengthSeconds: 305}),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Finesse: never the remix": {
			target: matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars", Album: "24K Magic"},
			results: []matching.TitleCandidate{
				artTrack("a", matching.TitleCandidate{Title: "Finesse", Artists: []string{"Bruno Mars"}, Album: "24K Magic", LengthSeconds: 191}),
				artTrack("b", matching.TitleCandidate{Title: "Finesse (Remix)", Artists: []string{"Bruno Mars", "Cardi B"}, Album: "Finesse (Remix)", LengthSeconds: 218}),
				artTrack("c", matching.TitleCandidate{Title: "FINESSE", Artists: []string{"Orco", "Bartofso", "Rockywhereyoubeen"}, Album: "FINESSE", LengthSeconds: 159, Explicit: true}),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Diamonds: the album track, but our own old download cannot justify a swap": {
			target: matching.TitleTarget{Title: "Diamonds", Artist: "Rihanna", Album: "Unapologetic"},
			results: []matching.TitleCandidate{
				artTrack("a", matching.TitleCandidate{Title: "Diamonds", Artists: []string{"Rihanna"}, Album: "Unapologetic", LengthSeconds: 226}),
				artTrack("b", matching.TitleCandidate{Title: "DIAMONDS (Sped Up)", Artists: []string{"Maktivity"}, Album: "DIAMONDS (Sped Up)", LengthSeconds: 103, Explicit: true}),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"I Ran: a compilation cut has no match": {
			target: matching.TitleTarget{Title: "I Ran (So Far Away)", Artist: "A Flock Of Seagulls", Album: "80s: 100 Remixes"},
			results: []matching.TitleCandidate{
				artTrack("a", matching.TitleCandidate{Title: "I Ran (So Far Away)", Artists: []string{"A Flock of Seagulls"}, Album: "A Flock of Seagulls", LengthSeconds: 305}),
				artTrack("b", matching.TitleCandidate{Title: "I Ran (So Far Away) (Re-Recorded)", Artists: []string{"A Flock Of Seagulls"}, Album: "100 '80s Classics (Re-Recorded / Remastered Versions)", LengthSeconds: 303}),
			},
		},
		"More Than a Feeling: a greatest-hits edit has no match": {
			target:  matching.TitleTarget{Title: "More Than a Feeling", Artist: "Boston", Album: "Greatest Hits"},
			results: []matching.TitleCandidate{artTrack("a", matching.TitleCandidate{Title: "More Than a Feeling", Artists: []string{"Boston"}, Album: "Boston", LengthSeconds: 286})},
		},
		"JACKIE BROWN: the catalog's 169 s rules out the 3:11 art track": {
			target:  matching.TitleTarget{Title: "JACKIE BROWN", Artist: "Brent Faiyaz", Album: "WASTELAND", LengthSeconds: 169},
			results: []matching.TitleCandidate{artTrack("a", matching.TitleCandidate{Title: "JACKIE BROWN", Artists: []string{"Brent Faiyaz"}, Album: "WASTELAND", LengthSeconds: 191, Explicit: true})},
		},
		"Nonstop: explicit over clean when both match, same cut as the current file": {
			target: matching.TitleTarget{Title: "Nonstop", Artist: "Drake", Album: "Scorpion"},
			results: []matching.TitleCandidate{
				artTrack("clean", matching.TitleCandidate{Title: "Nonstop", Artists: []string{"Drake"}, Album: "Scorpion", LengthSeconds: 239}),
				artTrack("explicit", matching.TitleCandidate{Title: "Nonstop", Artists: []string{"Drake"}, Album: "Scorpion", LengthSeconds: 239, Explicit: true}),
			},
			wantURL: "https://music.youtube.com/watch?v=explicit",
		},
		"Cold Heart (PNAU Remix): a single's album is its title, so it cannot disagree": {
			target: matching.TitleTarget{Title: "Cold Heart (PNAU Remix)", Artist: "Elton John", Album: "Cold Heart (PNAU Remix)"},
			results: []matching.TitleCandidate{
				artTrack("a", matching.TitleCandidate{Title: "Cold Heart (PNAU Remix)", Artists: []string{"Elton John", "Dua Lipa"}, Album: "The Lockdown Sessions", LengthSeconds: 203}),
				artTrack("b", matching.TitleCandidate{Title: "Hold Me Closer", Artists: []string{"Elton John", "Britney Spears"}, Album: "The Lockdown Sessions", LengthSeconds: 203}),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Solo (Reprise): the reprise, not Solo": {
			target: matching.TitleTarget{Title: "Solo (Reprise)", Artist: "Frank Ocean", Album: "Blonde"},
			results: []matching.TitleCandidate{
				artTrack("a", matching.TitleCandidate{Title: "Solo (Reprise)", Artists: []string{"Frank Ocean"}, Album: "Blonde", LengthSeconds: 79}),
				artTrack("b", matching.TitleCandidate{Title: "Solo", Artists: []string{"Frank Ocean"}, Album: "Blonde", LengthSeconds: 258}),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Valentina: the plain track over the bonus version with a feature": {
			target: matching.TitleTarget{Title: "Valentina", Artist: "Daniel Caesar", Album: "NEVER ENOUGH (Bonus Version)"},
			results: []matching.TitleCandidate{
				artTrack("a", matching.TitleCandidate{Title: "Valentina", Artists: []string{"Daniel Caesar"}, Album: "NEVER ENOUGH", LengthSeconds: 155}),
				artTrack("b", matching.TitleCandidate{Title: "Valentina (Bonus) (feat. Rick Ross)", Artists: []string{"Daniel Caesar", "Rick Ross"}, Album: "NEVER ENOUGH (Bonus Version)", LengthSeconds: 237, Explicit: true}),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
	}
}

func TestChooseTitle_PicksTheRightUploadForRealLibraryTracks(t *testing.T) {
	for name, tc := range realLibraryCases() {
		t.Run(name, func(t *testing.T) {
			got, decision, ok := matching.ChooseTitle(tc.target, tc.results)
			switch {
			case tc.wantURL == "" && ok:
				t.Fatalf("chose %s (%s), want no match", got.URL, decision.Reason)
			case tc.wantURL == "":
				return
			case !ok || got.URL != tc.wantURL:
				t.Fatalf("chose %q ok=%v, want %q", got.URL, ok, tc.wantURL)
			}
		})
	}
}

func TestEvaluate_AnUnknownAlbumIsNotAnotherAlbum(t *testing.T) {
	target := matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars", Album: "24K Magic"}
	pin := matching.TitleCandidate{Kind: matching.TitlePinnedVideo, Title: "Finesse", Artists: []string{"Bruno Mars"}}
	if d := matching.EvaluateTitle(target, pin); d.Outcome != matching.TitleVerify {
		t.Errorf("pinned video without album: decision = %+v, want verify", d)
	}
	pin.Album = "Greatest Hits"
	if d := matching.EvaluateTitle(target, pin); d.Outcome != matching.TitleReject {
		t.Errorf("known other album: decision = %+v, want reject", d)
	}
}

func TestEvaluate_UploadsNeedAFingerprintMatch(t *testing.T) {
	d := matching.EvaluateTitle(matching.TitleTarget{Title: "Nonstop", Artist: "Drake"},
		matching.TitleCandidate{Kind: matching.TitleUpload, Title: "Nonstop", Artists: []string{"Drake"}, LengthSeconds: 273})
	if d.Outcome != matching.TitleVerify {
		t.Errorf("decision = %+v, want verify", d)
	}
}

func TestEvaluate_RejectsWithTheReason(t *testing.T) {
	devil := matching.TitleTarget{Title: "Devil In A New Dress", Artist: "Kanye West", Album: "My Beautiful Dark Twisted Fantasy"}
	cases := []struct {
		name string
		t    matching.TitleTarget
		c    matching.TitleCandidate
		want string
	}{
		{
			"common words are part of the title", devil,
			matching.TitleCandidate{Kind: matching.TitleOfficialAudio, Title: "Devil New Dress", Artists: []string{"Kanye West"}, Album: devil.Album},
			"different title",
		},
		{
			"another artist", devil,
			matching.TitleCandidate{Kind: matching.TitleOfficialAudio, Title: "Devil In A New Dress", Artists: []string{"Rick Ross"}, Album: devil.Album},
			"artist not credited",
		},
		{
			"another version",
			matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars", LengthSeconds: 191},
			matching.TitleCandidate{Kind: matching.TitleOfficialAudio, Title: "Finesse (Remix)", Artists: []string{"Bruno Mars", "Cardi B"}, LengthSeconds: 218},
			"different version: want none, got remix",
		},
		{
			"catalog length disagrees",
			matching.TitleTarget{Title: "I Ran (So Far Away)", Artist: "A Flock of Seagulls", LengthSeconds: 238},
			matching.TitleCandidate{Kind: matching.TitleOfficialAudio, Title: "I Ran (So Far Away)", Artists: []string{"A Flock of Seagulls"}, LengthSeconds: 305},
			"length disagrees with the catalog length",
		},
		{
			"no catalog length and another album",
			matching.TitleTarget{Title: "More Than a Feeling", Artist: "Boston", Album: "Greatest Hits"},
			matching.TitleCandidate{Kind: matching.TitleOfficialAudio, Title: "More Than a Feeling", Artists: []string{"Boston"}, Album: "Boston", LengthSeconds: 286},
			"no catalog length and another album: cannot confirm the cut",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if d := matching.EvaluateTitle(tc.t, tc.c); d.Outcome != matching.TitleReject || d.Reason != tc.want {
				t.Errorf("decision = %+v, want reject %q", d, tc.want)
			}
		})
	}
}

func TestEvaluate_LengthAgreesOnTheAuthoritativeWindow(t *testing.T) {
	target := matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars", Album: "24K Magic", LengthSeconds: 200}
	tests := []struct {
		name   string
		length float64
		want   matching.TitleOutcome
	}{
		{"6 s off agrees (3% of 200)", 206, matching.TitleAccept},
		{"7 s off disagrees", 207, matching.TitleReject},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := artTrack("x", matching.TitleCandidate{Title: "Finesse", Artists: []string{"Bruno Mars"}, Album: "24K Magic", LengthSeconds: tt.length})
			if got := matching.EvaluateTitle(target, c).Outcome; got != tt.want {
				t.Errorf("Evaluate = %v, want %v", got, tt.want)
			}
		})
	}
}
