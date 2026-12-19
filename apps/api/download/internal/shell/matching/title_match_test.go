package matching_test

import (
	"altune/api/download/internal/shell/matching"
	"testing"
)

func artTrack(id, title, album string, length float64, explicit bool, artists ...string) matching.TitleCandidate {
	return matching.TitleCandidate{
		URL: "https://music.youtube.com/watch?v=" + id, Kind: matching.TitleOfficialAudio,
		Title: title, Artists: artists, Album: album, LengthSeconds: length, Explicit: explicit,
	}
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
				artTrack("a", "Human", "Crash", 266, false, "The Human League"),
				artTrack("b", "Human (Remastered 2003)", "The Very Best Of The Human League", 230, false, "The Human League"),
				artTrack("c", "Human (Extended Version)", "Crash", 305, false, "The Human League"),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Finesse: never the remix": {
			target: matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars", Album: "24K Magic"},
			results: []matching.TitleCandidate{
				artTrack("a", "Finesse", "24K Magic", 191, false, "Bruno Mars"),
				artTrack("b", "Finesse (Remix)", "Finesse (Remix)", 218, false, "Bruno Mars", "Cardi B"),
				artTrack("c", "FINESSE", "FINESSE", 159, true, "Orco", "Bartofso", "Rockywhereyoubeen"),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Diamonds: the album track, but our own old download cannot justify a swap": {
			target: matching.TitleTarget{Title: "Diamonds", Artist: "Rihanna", Album: "Unapologetic"},
			results: []matching.TitleCandidate{
				artTrack("a", "Diamonds", "Unapologetic", 226, false, "Rihanna"),
				artTrack("b", "DIAMONDS (Sped Up)", "DIAMONDS (Sped Up)", 103, true, "Maktivity"),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"I Ran: a compilation cut has no match": {
			target: matching.TitleTarget{Title: "I Ran (So Far Away)", Artist: "A Flock Of Seagulls", Album: "80s: 100 Remixes"},
			results: []matching.TitleCandidate{
				artTrack("a", "I Ran (So Far Away)", "A Flock of Seagulls", 305, false, "A Flock of Seagulls"),
				artTrack("b", "I Ran (So Far Away) (Re-Recorded)", "100 '80s Classics (Re-Recorded / Remastered Versions)", 303, false, "A Flock Of Seagulls"),
			},
		},
		"More Than a Feeling: a greatest-hits edit has no match": {
			target:  matching.TitleTarget{Title: "More Than a Feeling", Artist: "Boston", Album: "Greatest Hits"},
			results: []matching.TitleCandidate{artTrack("a", "More Than a Feeling", "Boston", 286, false, "Boston")},
		},
		"JACKIE BROWN: the catalog's 169 s rules out the 3:11 art track": {
			target:  matching.TitleTarget{Title: "JACKIE BROWN", Artist: "Brent Faiyaz", Album: "WASTELAND", LengthSeconds: 169},
			results: []matching.TitleCandidate{artTrack("a", "JACKIE BROWN", "WASTELAND", 191, true, "Brent Faiyaz")},
		},
		"Nonstop: explicit over clean when both match, same cut as the current file": {
			target: matching.TitleTarget{Title: "Nonstop", Artist: "Drake", Album: "Scorpion"},
			results: []matching.TitleCandidate{
				artTrack("clean", "Nonstop", "Scorpion", 239, false, "Drake"),
				artTrack("explicit", "Nonstop", "Scorpion", 239, true, "Drake"),
			},
			wantURL: "https://music.youtube.com/watch?v=explicit",
		},
		"Cold Heart (PNAU Remix): a single's album is its title, so it cannot disagree": {
			target: matching.TitleTarget{Title: "Cold Heart (PNAU Remix)", Artist: "Elton John", Album: "Cold Heart (PNAU Remix)"},
			results: []matching.TitleCandidate{
				artTrack("a", "Cold Heart (PNAU Remix)", "The Lockdown Sessions", 203, false, "Elton John", "Dua Lipa"),
				artTrack("b", "Hold Me Closer", "The Lockdown Sessions", 203, false, "Elton John", "Britney Spears"),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Solo (Reprise): the reprise, not Solo": {
			target: matching.TitleTarget{Title: "Solo (Reprise)", Artist: "Frank Ocean", Album: "Blonde"},
			results: []matching.TitleCandidate{
				artTrack("a", "Solo (Reprise)", "Blonde", 79, false, "Frank Ocean"),
				artTrack("b", "Solo", "Blonde", 258, false, "Frank Ocean"),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
		"Valentina: the plain track over the bonus version with a feature": {
			target: matching.TitleTarget{Title: "Valentina", Artist: "Daniel Caesar", Album: "NEVER ENOUGH (Bonus Version)"},
			results: []matching.TitleCandidate{
				artTrack("a", "Valentina", "NEVER ENOUGH", 155, false, "Daniel Caesar"),
				artTrack("b", "Valentina (Bonus) (feat. Rick Ross)", "NEVER ENOUGH (Bonus Version)", 237, true, "Daniel Caesar", "Rick Ross"),
			},
			wantURL: "https://music.youtube.com/watch?v=a",
		},
	}
}

func TestChoose_RealLibraryCases(t *testing.T) {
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
			c := artTrack("x", "Finesse", "24K Magic", tt.length, false, "Bruno Mars")
			if got := matching.EvaluateTitle(target, c).Outcome; got != tt.want {
				t.Errorf("Evaluate = %v, want %v", got, tt.want)
			}
		})
	}
}
