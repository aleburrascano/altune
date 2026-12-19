package matching_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/music"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestRank_PicksTheBestCandidate(t *testing.T) {
	tests := []struct {
		name       string
		track      matching.RankTrack
		candidates []core.AudioCandidate
		wantNil    bool
		wantTitle  string
		wantReason string
	}{
		{
			name: "topic channel preferred when identity >= 60",
			track: matching.RankTrack{
				Title:           "Blinding Lights",
				Artist:          "The Weeknd",
				ExpectedSeconds: 200,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=vevo1",
					downloadtest.WithTitle("The Weeknd - Blinding Lights"),
					downloadtest.WithChannel("TheWeekndVEVO"),
					downloadtest.WithDuration(203),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(500_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=topic1",
					downloadtest.WithTitle("Blinding Lights"),
					downloadtest.WithChannel("The Weeknd - Topic"),
					downloadtest.WithDuration(200),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(10_000_000),
				),
			},
			wantTitle:  "Blinding Lights",
			wantReason: "topic channel candidate should be preferred over VEVO when identity >= 60",
		},
		{
			name: "exact duration match scores highest among non-topic candidates",
			track: matching.RankTrack{
				Title:           "Starboy",
				Artist:          "The Weeknd",
				ExpectedSeconds: 230,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=far",
					downloadtest.WithTitle("The Weeknd - Starboy (Extended Remix)"),
					downloadtest.WithChannel("RandomUploader"),
					downloadtest.WithDuration(300),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(1_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=close",
					downloadtest.WithTitle("The Weeknd - Starboy (Audio)"),
					downloadtest.WithChannel("AnotherUploader"),
					downloadtest.WithDuration(231),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(1_000),
				),
			},
			wantTitle:  "The Weeknd - Starboy (Audio)",
			wantReason: "candidate with duration within the tight length window (2s) should score higher than one 70s off",
		},
		{
			name: "no candidates returns nil",
			track: matching.RankTrack{
				Title:  "Nonexistent",
				Artist: "Nobody",
			},
			candidates: []core.AudioCandidate{},
			wantNil:    true,
			wantReason: "empty candidate list must return nil",
		},
		{
			name: "all candidates below identity threshold filtered out",
			track: matching.RankTrack{
				Title:           "Save Your Tears",
				Artist:          "The Weeknd",
				ExpectedSeconds: 215,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=cook1",
					downloadtest.WithTitle("Cooking Tutorial Episode 47"),
					downloadtest.WithChannel("CookingChannel"),
					downloadtest.WithDuration(215),
					downloadtest.WithCategories([]string{"Howto & Style"}),
					downloadtest.WithViewCount(50_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=fin1",
					downloadtest.WithTitle("Random Podcast About Finance"),
					downloadtest.WithChannel("FinanceBro"),
					downloadtest.WithDuration(3600),
					downloadtest.WithCategories([]string{"Education"}),
					downloadtest.WithViewCount(10_000),
				),
			},
			wantNil:    true,
			wantReason: "candidates with titles completely unrelated to track should score identity < 60 and be filtered out",
		},
		{
			name: "highest composite score wins among non-topic candidates",
			track: matching.RankTrack{
				Title:           "Die For You",
				Artist:          "The Weeknd",
				ExpectedSeconds: 260,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=vevo2",
					downloadtest.WithTitle("The Weeknd - Die For You (Official Video)"),
					downloadtest.WithChannel("TheWeekndVEVO"),
					downloadtest.WithDuration(262),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(900_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=lyrics1",
					downloadtest.WithTitle("The Weeknd - Die For You (Lyrics)"),
					downloadtest.WithChannel("LyricsChannel"),
					downloadtest.WithDuration(261),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(50_000_000),
				),
			},
			wantTitle:  "The Weeknd - Die For You (Official Video)",
			wantReason: "VEVO channel (0.8) + highest views + Music category should beat a lyrics channel (0.3)",
		},
		{
			name: "nil candidates returns nil",
			track: matching.RankTrack{
				Title:  "Test",
				Artist: "Test",
			},
			candidates: nil,
			wantNil:    true,
			wantReason: "nil candidate slice must return nil",
		},
		{
			name: "topic channel wins over VEVO even with fewer views",
			track: matching.RankTrack{
				Title:           "After Hours",
				Artist:          "The Weeknd",
				ExpectedSeconds: 361,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=vevo3",
					downloadtest.WithTitle("The Weeknd - After Hours (Official Video)"),
					downloadtest.WithChannel("TheWeekndVEVO"),
					downloadtest.WithDuration(362),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(800_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=topic2",
					downloadtest.WithTitle("After Hours"),
					downloadtest.WithChannel("The Weeknd - Topic"),
					downloadtest.WithDuration(361),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(5_000_000),
				),
			},
			wantTitle:  "After Hours",
			wantReason: "topic channel is unconditionally preferred over non-topic when identity passes threshold",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := best(tt.track, tt.candidates...)

			switch {
			case tt.wantNil && got != nil:
				t.Fatalf("expected nil, got candidate with title %q — %s", got.Title, tt.wantReason)
			case tt.wantNil:
				return
			case got == nil:
				t.Fatalf("expected candidate with title %q, got nil — %s", tt.wantTitle, tt.wantReason)
			}
			if got.Title != tt.wantTitle {
				t.Errorf("got title %q, want %q — %s", got.Title, tt.wantTitle, tt.wantReason)
			}
		})
	}
}

func TestRankCandidates_TieIsDeterministicAndPrefersExpectedLength(t *testing.T) {
	track := matching.RankTrack{Title: "Blinding Lights", Artist: "The Weeknd", ExpectedSeconds: 200}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://youtube.com/watch?v=slowed",
			downloadtest.WithTitle("Blinding Lights"),
			downloadtest.WithChannel("The Weeknd - Topic"),
			downloadtest.WithDuration(240),
			downloadtest.WithCategories([]string{"Music"}),
		),
		downloadtest.Candidate(
			"https://youtube.com/watch?v=master",
			downloadtest.WithTitle("Blinding Lights"),
			downloadtest.WithChannel("The Weeknd - Topic"),
			downloadtest.WithDuration(200),
			downloadtest.WithCategories([]string{"Music"}),
		),
	}

	for i := 0; i < 50; i++ {
		ranked, _ := rank(track, candidates...)
		if len(ranked) != 2 {
			t.Fatalf("expected both candidates ranked, got %d", len(ranked))
		}
		if ranked[0].URL != "https://youtube.com/watch?v=master" {
			t.Fatalf("run %d selected %q; the master must win a full identity tie on expected length",
				i, ranked[0].URL)
		}
	}
}

func TestRankCandidates_TotalTieIsStillDeterministic(t *testing.T) {
	track := matching.RankTrack{Title: "Song", Artist: "Artist"}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://b.example/x",
			downloadtest.WithTitle("Artist - Song"),
			downloadtest.WithChannel("Artist - Topic"),
		),
		downloadtest.Candidate(
			"https://a.example/x",
			downloadtest.WithTitle("Artist - Song"),
			downloadtest.WithChannel("Artist - Topic"),
		),
	}

	first, _ := rank(track, candidates...)
	if len(first) == 0 {
		t.Fatal("expected candidates to survive the identity gate")
	}
	for i := 0; i < 50; i++ {
		again, _ := rank(track, candidates...)
		if again[0].URL != first[0].URL {
			t.Fatalf("run %d picked %q, first run picked %q — ranking is not deterministic",
				i, again[0].URL, first[0].URL)
		}
	}
}

func TestAcquisitionMatchingRegression(t *testing.T) {
	tests := []struct {
		name         string
		track        matching.RankTrack
		candidates   []core.AudioCandidate
		wantNil      bool
		wantChannel  string
		wantContains string
		description  string
	}{
		{
			name: "die hard by intended artist prefers correct Topic channel",
			track: matching.RankTrack{
				Title:           "Die Hard",
				Artist:          "Dr. Dre",
				ExpectedSeconds: 280,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=kendrick",
					downloadtest.WithTitle("DIE HARD"),
					downloadtest.WithChannel("Kendrick Lamar - Topic"),
					downloadtest.WithDuration(240),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(65_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=dre",
					downloadtest.WithTitle("Die Hard"),
					downloadtest.WithChannel("Dr. Dre - Topic"),
					downloadtest.WithDuration(282),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(5_000_000),
				),
			},
			wantChannel:  "Dr. Dre - Topic",
			wantContains: "Die Hard",
			description:  "must prefer Topic channel matching track artist over wrong-artist Topic channel",
		},
		{
			name: "die hard kendrick is correct when artist is kendrick",
			track: matching.RankTrack{
				Title:           "DIE HARD",
				Artist:          "Kendrick Lamar",
				ExpectedSeconds: 238,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=kendrick",
					downloadtest.WithTitle("Kendrick Lamar - DIE HARD (Official Audio)"),
					downloadtest.WithChannel("Kendrick Lamar - Topic"),
					downloadtest.WithDuration(240),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(65_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=dre",
					downloadtest.WithTitle("Dr. Dre - Die Hard ft. Eminem"),
					downloadtest.WithChannel("Dr. Dre - Topic"),
					downloadtest.WithDuration(282),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(5_000_000),
				),
			},
			wantChannel:  "Kendrick Lamar - Topic",
			wantContains: "Kendrick",
			description:  "must pick Kendrick's Topic channel when artist IS Kendrick",
		},
		{
			name: "topic channel beats vevo for exact match",
			track: matching.RankTrack{
				Title:           "Blinding Lights",
				Artist:          "The Weeknd",
				ExpectedSeconds: 200,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=vevo",
					downloadtest.WithTitle("The Weeknd - Blinding Lights (Official Video)"),
					downloadtest.WithChannel("TheWeekndVEVO"),
					downloadtest.WithDuration(203),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(500_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=topic",
					downloadtest.WithTitle("Blinding Lights"),
					downloadtest.WithChannel("The Weeknd - Topic"),
					downloadtest.WithDuration(200),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(10_000_000),
				),
			},
			wantChannel: "The Weeknd - Topic",
			description: "topic channel is preferred over VEVO",
		},
		{
			name: "title-only match penalized below combined match",
			track: matching.RankTrack{
				Title:           "Lose Yourself",
				Artist:          "Eminem",
				ExpectedSeconds: 326,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=eminem",
					downloadtest.WithTitle("Eminem - Lose Yourself (Official Video)"),
					downloadtest.WithChannel("EminemVEVO"),
					downloadtest.WithDuration(328),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(1_000_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=motivation",
					downloadtest.WithTitle("Lose Yourself - Motivational Speech"),
					downloadtest.WithChannel("MotivationHub"),
					downloadtest.WithDuration(600),
					downloadtest.WithCategories([]string{"Education"}),
					downloadtest.WithViewCount(50_000_000),
				),
			},
			wantContains: "Eminem",
			description:  "combined artist+title match must beat title-only non-music result",
		},
		{
			name: "unrelated candidates filtered out",
			track: matching.RankTrack{
				Title:           "Save Your Tears",
				Artist:          "The Weeknd",
				ExpectedSeconds: 215,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=cook1",
					downloadtest.WithTitle("Cooking Tutorial Episode 47"),
					downloadtest.WithChannel("CookingChannel"),
					downloadtest.WithDuration(215),
					downloadtest.WithCategories([]string{"Howto & Style"}),
					downloadtest.WithViewCount(50_000),
				),
			},
			wantNil:     true,
			description: "completely unrelated candidates must be filtered by identity threshold",
		},
		{
			name: "feat track prefers candidate naming the featured artist",
			track: matching.RankTrack{
				Title:           "Smaxk Or Die (feat. Playboi Carti)",
				Artist:          "Fatt Smaxk",
				ExpectedSeconds: 0,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=solo",
					downloadtest.WithTitle("Fatt Smaxk - Smaxk Or Die (Official Music Video) | [Dir. By Kharkee]"),
					downloadtest.WithChannel("FattSmaxkVEVO"),
					downloadtest.WithDuration(150),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(2_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=feat",
					downloadtest.WithTitle("Fatt Smaxk - Smaxk Or Die (feat. Playboi Carti)"),
					downloadtest.WithChannel("FattSmaxk"),
					downloadtest.WithDuration(181),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(50_000),
				),
			},
			wantContains: "feat. Playboi Carti",
			description:  "a (feat. X) track must prefer a candidate naming X over an equally-scored, higher-view solo cut",
		},
		{
			name: "same title different artists picks correct one by channel",
			track: matching.RankTrack{
				Title:           "Circles",
				Artist:          "Post Malone",
				ExpectedSeconds: 215,
			},
			candidates: []core.AudioCandidate{
				downloadtest.Candidate(
					"https://youtube.com/watch?v=postmalone",
					downloadtest.WithTitle("Circles"),
					downloadtest.WithChannel("Post Malone - Topic"),
					downloadtest.WithDuration(215),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(20_000_000),
				),
				downloadtest.Candidate(
					"https://youtube.com/watch?v=macmiller",
					downloadtest.WithTitle("Circles"),
					downloadtest.WithChannel("Mac Miller - Topic"),
					downloadtest.WithDuration(283),
					downloadtest.WithCategories([]string{"Music"}),
					downloadtest.WithViewCount(15_000_000),
				),
			},
			wantChannel: "Post Malone - Topic",
			description: "when both are Topic channels, prefer the one matching the expected artist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := best(tt.track, tt.candidates...)

			switch {
			case tt.wantNil && got != nil:
				t.Fatalf("expected nil, got %q by %q — %s", got.Title, got.Channel, tt.description)
			case tt.wantNil:
				return
			case got == nil:
				t.Fatalf("expected a candidate, got nil — %s", tt.description)
			}

			if tt.wantChannel != "" && got.Channel != tt.wantChannel {
				t.Errorf("wrong channel: got %q, want %q — %s", got.Channel, tt.wantChannel, tt.description)
			}
			if tt.wantContains != "" && !strings.Contains(got.Title, tt.wantContains) {
				t.Errorf("title %q does not contain %q — %s", got.Title, tt.wantContains, tt.description)
			}
		})
	}
}

func TestRank_SoundCloudFillsGap(t *testing.T) {
	track := matching.RankTrack{Title: "Fell In Love", Artist: "Lil Tecca", ExpectedSeconds: 150}

	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://soundcloud.com/liltecca/fell-in-love",
			downloadtest.WithTitle("Lil Tecca - Fell In Love"),
			downloadtest.WithChannel("Lil Tecca"),
			downloadtest.WithDuration(150),
		),
	}

	got := best(track, candidates...)
	if got == nil {
		t.Fatal("expected the SoundCloud candidate to be selected, got nil")
	}
	if got.URL != "https://soundcloud.com/liltecca/fell-in-love" {
		t.Fatalf("selected wrong candidate: %+v", got)
	}
}

func TestRank_TopicChannelBeatsSoundCloud(t *testing.T) {
	track := matching.RankTrack{Title: "Blinding Lights", Artist: "The Weeknd", ExpectedSeconds: 200}

	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://soundcloud.com/x/blinding-lights",
			downloadtest.WithTitle("The Weeknd - Blinding Lights"),
			downloadtest.WithChannel("The Weeknd"),
			downloadtest.WithDuration(200),
		),
		downloadtest.Candidate(
			"https://youtube.com/watch?v=topic",
			downloadtest.WithTitle("Blinding Lights"),
			downloadtest.WithChannel("The Weeknd - Topic"),
			downloadtest.WithDuration(200),
			downloadtest.WithCategories([]string{"Music"}),
		),
	}

	got := best(track, candidates...)
	if got == nil {
		t.Fatal("expected a candidate to be selected, got nil")
	}
	if got.URL != "https://youtube.com/watch?v=topic" {
		t.Fatalf("Topic channel must win over SoundCloud; got %+v", got)
	}
}

func TestUnrequestedQualifiers_InstrumentalAndAccuracyClaimAreVetoed(t *testing.T) {
	veto, qualifiers := matching.UnrequestedQualifiers("Rollacoasta", "prettifun", "prettifun - Rollacoasta (Instrumental) [100% Accurate]")
	assertLabels(t, "veto", veto, []string{"instrumental", "100% accurate"})
	assertLabels(t, "qualifiers", qualifiers, nil)
}

func TestUnrequestedQualifiers_ZeroWidthSpaceInsideQualifierIsStillVetoed(t *testing.T) {
	veto, qualifiers := matching.UnrequestedQualifiers("Rollacoasta", "prettifun", "prettifun - Rollacoasta (Instru\u200bmental)")
	assertLabels(t, "veto", veto, []string{"instrumental"})
	assertLabels(t, "qualifiers", qualifiers, nil)
}

func TestUnrequestedQualifiers_ReactionVideoIsVetoed(t *testing.T) {
	veto, qualifiers := matching.UnrequestedQualifiers("8AM In Charlotte", "Drake", "ImDontai Reacts To Drake 8AM In Charlotte")
	assertLabels(t, "veto", veto, []string{"reacts"})
	assertLabels(t, "qualifiers", qualifiers, nil)
}

func TestUnrequestedQualifiers_RadioEditIsQualifierNotEdit(t *testing.T) {
	veto, qualifiers := matching.UnrequestedQualifiers("Song", "Someone", "Song (Radio Edit)")
	assertLabels(t, "veto", veto, nil)
	assertLabels(t, "qualifiers", qualifiers, []string{"radio edit"})
}

func TestUnrequestedQualifiers_RequestedWordInTrackTitleIsNotAQualifier(t *testing.T) {
	veto, qualifiers := matching.UnrequestedQualifiers("Live Forever", "Oasis", "Live Forever (Remastered)")
	assertLabels(t, "veto", veto, nil)
	assertLabels(t, "qualifiers", qualifiers, nil)
}

func TestUnrequestedQualifiers_RequestedWordAtEndOfTrackTitleIsNotAQualifier(t *testing.T) {
	veto, qualifiers := matching.UnrequestedQualifiers("Forever Live", "Oasis", "Forever Live (Remastered)")
	assertLabels(t, "veto", veto, nil)
	assertLabels(t, "qualifiers", qualifiers, nil)
}

func TestRankCandidates_AcousticLosesToTheMasterOnTheSameTopicChannel(t *testing.T) {
	track := matching.RankTrack{Title: "Sunglasses at Night", Artist: "Corey Hart", ExpectedSeconds: 232}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://youtube.com/watch?v=acoustic000",
			downloadtest.WithTitle("Sunglasses at Night (Acoustic Version)"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(232),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(9_000_000),
		),
		downloadtest.Candidate(
			"https://youtube.com/watch?v=master00000",
			downloadtest.WithTitle("Sunglasses at Night"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(232),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(1_000),
		),
	}

	ranked, _ := rank(track, candidates...)
	if len(ranked) != 1 {
		t.Fatalf("ranked = %d, want exactly the master (the acoustic upload is vetoed outright)", len(ranked))
	}
	if ranked[0].Title != "Sunglasses at Night" {
		t.Fatalf("selected %q — an identical-length acoustic take must never beat the master",
			ranked[0].Title)
	}
}

func TestRankCandidates_MusicVideoLosesToPlainAudio(t *testing.T) {
	track := matching.RankTrack{Title: "Never Surrender", Artist: "Corey Hart", ExpectedSeconds: 262}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://youtube.com/watch?v=video000000",
			downloadtest.WithTitle("Never Surrender (Official Music Video)"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(262),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(8_000_000),
		),
		downloadtest.Candidate(
			"https://youtube.com/watch?v=audio000000",
			downloadtest.WithTitle("Never Surrender"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(262),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(3_000),
		),
	}

	ranked, _ := rank(track, candidates...)
	if ranked[0].Title != "Never Surrender" {
		t.Fatalf("selected %q — the plain audio must outrank the video container", ranked[0].Title)
	}
}

func TestRankCandidates_ProvenanceStillBeatsQualifierDistanceOffTopic(t *testing.T) {
	track := matching.RankTrack{Title: "Die For You", Artist: "The Weeknd", ExpectedSeconds: 260}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://youtube.com/watch?v=lyrics00000",
			downloadtest.WithTitle("The Weeknd - Die For You (Lyrics)"),
			downloadtest.WithChannel("LyricsChannel"),
			downloadtest.WithDuration(261),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(50_000_000),
		),
		downloadtest.Candidate(
			"https://youtube.com/watch?v=vevo0000000",
			downloadtest.WithTitle("The Weeknd - Die For You (Official Video)"),
			downloadtest.WithChannel("TheWeekndVEVO"),
			downloadtest.WithDuration(262),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(900_000_000),
		),
	}

	ranked, _ := rank(track, candidates...)
	if ranked[0].Channel != "TheWeekndVEVO" {
		t.Fatalf("selected %q — off Topic, label provenance outranks a shorter qualifier list", ranked[0].Channel)
	}
}

func TestUnrequestedQualifiers(t *testing.T) {
	tests := []struct {
		name           string
		title, artist  string
		candidate      string
		wantVeto       []string
		wantQualifiers []string
	}{
		{"unbracketed slowed and reverb", "Song", "Someone", "Someone - Song slowed + reverb", []string{"slowed", "reverb"}, nil},
		{"punctuation folded", "Song", "Someone", "Song 100 accurate", []string{"100% accurate"}, nil},
		{"fullwidth brackets", "Song", "Someone", "Song （Live）", []string{"live"}, nil},
		{"remixed labelled remix", "Song", "Someone", "Song remixed", []string{"remix"}, nil},
		{"mix is a whole word", "Song", "Someone", "Song (Remix) mix", []string{"remix", "mix"}, nil},
		{"remix does not match mix", "Song", "Someone", "Song (Remix)", []string{"remix"}, nil},
		{"acapella spellings share a label", "Song", "Someone", "Song acapella (A Cappella)", []string{"a cappella"}, nil},
		{"title order and deduplicated", "Song", "Someone", "Song (Live) [Snippet] live leaked leak", []string{"live", "snippet", "leak"}, nil},
		{"phrases", "Song", "Someone", "Someone Type Beat - Song In The Booth Sped Up 8D", []string{"type beat", "in the booth", "sped up", "8d"}, nil},
		{"lone phrase word is not the phrase", "Song", "Someone", "Song in the studio type", nil, nil},
		{"veto and qualifiers split", "Song", "Someone", "Song (Extended Version) [Karaoke]", []string{"karaoke"}, []string{"extended", "version"}},
		{"bare edit is a qualifier", "Song", "Someone", "Song (Edit)", nil, []string{"edit"}},
		{"artist word is requested", "Song", "Live", "Live - Song", nil, nil},
		{"title phrase is requested", "Slowed Down", "Someone", "Slowed Down (Reverb)", []string{"reverb"}, nil},
		{"requested qualifier in title brackets", "Song (Remix)", "Someone", "Song (Remix)", nil, nil},
		{"feature credit is never a qualifier", "Song", "Someone", "Song (feat. Live Cover Band)", nil, nil},
		{"unbracketed feature credit", "Song", "Someone", "Song ft. Live Band", nil, nil},
		{"feature credit stops at a separator", "Song", "Someone", "Song ft. Other - Instrumental", []string{"instrumental"}, nil},
		{"fullwidth feature credit stops at its bracket", "Song", "Someone", "Song （feat. Other） （Instrumental）", []string{"instrumental"}, nil},
		{"remastered is not a qualifier", "Song", "Someone", "Song (Remastered 2011)", nil, nil},
		{"empty candidate", "Song", "Someone", "", nil, nil},
		{"empty track", "", "", "Song (Cover)", []string{"cover"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			veto, qualifiers := matching.UnrequestedQualifiers(tt.title, tt.artist, tt.candidate)
			assertLabels(t, "veto of "+tt.candidate, veto, tt.wantVeto)
			assertLabels(t, "qualifiers of "+tt.candidate, qualifiers, tt.wantQualifiers)
		})
	}
}

func FuzzUnrequestedQualifiers(f *testing.F) {
	f.Add("Rollacoasta", "prettifun", "prettifun - Rollacoasta (Instrumental) [100% Accurate]")
	f.Add("8AM In Charlotte", "Drake", "ImDontai Reacts To Drake 8AM In Charlotte")
	f.Add("Song", "Someone", "Song （feat. Other） （Radio Edit） a")
	labels := music.KnownVersionLabels()
	f.Fuzz(func(t *testing.T, title, artist, candidate string) {
		veto, qualifiers := matching.UnrequestedQualifiers(title, artist, candidate)
		seen := make(map[string]bool)
		for _, label := range append(veto, qualifiers...) {
			if !labels[label] || seen[label] {
				t.Fatalf("acquisition.UnrequestedQualifiers(%q, %q, %q) = %v, %v: %q is unknown or repeated", title, artist, candidate, veto, qualifiers, label)
			}
			seen[label] = true
		}
	})
}

func TestUnrequestedQualifiers_TitlesFromTheOutsideWorld(t *testing.T) {
	longCandidate := "Song" + strings.Repeat(" (Live)", 5000) + " [Instrumental]"
	tests := []struct {
		name           string
		title, artist  string
		candidate      string
		wantVeto       []string
		wantQualifiers []string
	}{
		{"all caps instrumental upload is vetoed", "SPEED DEMON", "Lucy Bedroque", "Lucy Bedroque - SPEED DEMON (INSTRUMENTAL)", []string{"instrumental"}, nil},
		{"lower case track title still requests the word", "live forever", "oasis", "LIVE FOREVER (LIVE)", nil, nil},
		{"veto order follows the title not the lexicon", "Song", "Someone", "Song [Karaoke] (Instrumental) reverb slowed", []string{"karaoke", "instrumental", "reverb", "slowed"}, nil},
		{"fullwidth letters are folded", "Song", "Someone", "Song （ＬＩＶＥ）", []string{"live"}, nil},
		{"lenticular brackets are separators", "Song", "Someone", "Song【Instrumental】", []string{"instrumental"}, nil},
		{"corner brackets are separators", "Song", "Someone", "Song「Live」", []string{"live"}, nil},
		{"en dash is a separator", "Song", "Someone", "Song–Instrumental", []string{"instrumental"}, nil},
		{"unclosed bracket still carries its qualifier", "Song", "Someone", "Song (Instrumental", []string{"instrumental"}, nil},
		{"stray closing bracket still carries its qualifier", "Song", "Someone", "Song Instrumental)", []string{"instrumental"}, nil},
		{"nested brackets carry both qualifiers", "Song", "Someone", "Song [Live (Instrumental)]", []string{"live", "instrumental"}, nil},
		{"hyphenated sped up", "Song", "Someone", "Song (sped-up)", []string{"sped up"}, nil},
		{"accuracy claim without a space", "Song", "Someone", "Song [100%Accurate]", []string{"100% accurate"}, nil},
		{"live version splits into both families", "Song", "Someone", "Song (Live Version)", []string{"live"}, []string{"version"}},
		{"repeated qualifier in mixed case is reported once", "Song", "Someone", "Song (LIVE) live Live", []string{"live"}, nil},
		{"live inside a longer word is not live", "Song", "Someone", "Song (Livestream Audio)", nil, nil},
		{"mix inside a longer word is not mix", "Song", "Someone", "Song (Mixtape Version)", nil, []string{"version"}},
		{"8d inside a longer token is not 8d", "Song", "Someone", "Song 18d", nil, nil},
		{"title containing live as a substring does not request live", "Delivery", "Someone", "Delivery (Live)", []string{"live"}, nil},
		{"title word mix does not request remix", "Mix Tape", "Someone", "Mix Tape (Remix)", []string{"remix"}, nil},
		{"nightcore uploader prefix is vetoed", "Song", "Someone", "Nightcore - Song", []string{"nightcore"}, nil},
		{"very long candidate is reported once per qualifier", "Song", "Someone", longCandidate, []string{"live", "instrumental"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			veto, qualifiers := matching.UnrequestedQualifiers(tt.title, tt.artist, tt.candidate)
			assertLabels(t, "veto", veto, tt.wantVeto)
			assertLabels(t, "qualifiers", qualifiers, tt.wantQualifiers)
		})
	}
}

func TestUnrequestedQualifiers_DotCommaAndUnderscoreAreSeparators(t *testing.T) {
	tests := []struct {
		candidate string
		wantVeto  []string
	}{
		{"Song_Instrumental", []string{"instrumental"}},
		{"Song.Instrumental", []string{"instrumental"}},
		{"Song,Live", []string{"live"}},
		{"Song...Live", []string{"live"}},
		{"Song (Slowed.Reverb)", []string{"slowed", "reverb"}},
		{"Song (Slowed_Reverb)", []string{"slowed", "reverb"}},
	}
	for _, tt := range tests {
		t.Run(tt.candidate, func(t *testing.T) {
			veto, _ := matching.UnrequestedQualifiers("Song", "Someone", tt.candidate)
			assertLabels(t, "veto", veto, tt.wantVeto)
		})
	}
}

func TestUnrequestedQualifiers_UnicodeDashSeparatorsAfterFeatureCredit(t *testing.T) {
	tests := []struct {
		name      string
		separator rune
	}{
		{"hyphen", '‐'},
		{"non-breaking hyphen", '‑'},
		{"figure dash", '‒'},
		{"horizontal bar", '―'},
		{"minus sign", '−'},
		{"small em dash", '﹘'},
		{"small hyphen-minus", '﹣'},
		{"fullwidth hyphen-minus", '－'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidate := "Someone " + string(tt.separator) + " Song ft. Other " + string(tt.separator) + " Instrumental"
			veto, _ := matching.UnrequestedQualifiers("Song", "Someone", candidate)
			assertLabels(t, "veto", veto, []string{"instrumental"})
		})
	}
}

func TestUnrequestedQualifiers_RemasterStyleMixIsNotAQualifier(t *testing.T) {
	for _, title := range []string{
		"Come Together (2019 Mix)",
		"Come Together (Original Mix)",
		"Come Together (Stereo Mix)",
		"Come Together (Mono Mix)",
		"Come Together (Album Mix)",
	} {
		veto, qualifiers := matching.UnrequestedQualifiers("Come Together", "The Beatles", title)
		assertLabels(t, title+" veto", veto, nil)
		assertLabels(t, title+" qualifiers", qualifiers, nil)
	}
}

func TestUnrequestedQualifiers_OtherMixesStayVetoed(t *testing.T) {
	for _, title := range []string{"Song (Who Mix?)", "Song (Club Mix)"} {
		veto, _ := matching.UnrequestedQualifiers("Song", "A", title)
		assertLabels(t, title+" veto", veto, []string{"mix"})
	}
}

func TestRank_RejectsUnrequestedVersionBeforeDownload(t *testing.T) {
	track := matching.RankTrack{Title: "Rollacoasta", Artist: "prettifun", ExpectedSeconds: 159}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://youtube.com/watch?v=instrumental",
			downloadtest.WithTitle("prettifun - Rollacoasta (Instrumental) [100% Accurate]"),
			downloadtest.WithChannel("ProdADN"),
			downloadtest.WithDuration(159),
			downloadtest.WithCategories([]string{"Music"}),
		),
		downloadtest.Candidate(
			"https://youtube.com/watch?v=clean",
			downloadtest.WithTitle("Rollacoasta"),
			downloadtest.WithChannel("prettifun"),
			downloadtest.WithDuration(159),
			downloadtest.WithCategories([]string{"Music"}),
		),
	}

	ranked, rejected := rank(track, candidates...)

	if len(ranked) != 1 || ranked[0].URL != "https://youtube.com/watch?v=clean" {
		t.Fatalf("ranked = %v, want only the clean upload", ranked)
	}
	if len(rejected) != 1 || rejected[0].Stage != matching.StageQualifier || rejected[0].Reason != "unrequested instrumental, 100% accurate" {
		t.Fatalf("rejected = %+v, want one qualifier rejection naming its labels", rejected)
	}
}

func TestRank_RadioEditRanksAfterEveryCleanCandidate(t *testing.T) {
	track := matching.RankTrack{Title: "Harbour Lights", Artist: "The Marram", ExpectedSeconds: 236}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://x.example/edit",
			downloadtest.WithTitle("Harbour Lights (Radio Edit)"),
			downloadtest.WithChannel("The Marram - Topic"),
			downloadtest.WithDuration(236),
			downloadtest.WithCategories([]string{"Music"}),
		),
		downloadtest.Candidate(
			"https://x.example/clean",
			downloadtest.WithTitle("Harbour Lights"),
			downloadtest.WithChannel("The Marram - Topic"),
			downloadtest.WithDuration(200),
			downloadtest.WithCategories([]string{"Music"}),
		),
	}

	ranked, rejected := rank(track, candidates...)

	if len(rejected) != 0 || len(ranked) != 2 || ranked[0].URL != "https://x.example/clean" {
		t.Fatalf("ranked = %v rejected = %v, want the clean upload first and the edit kept", ranked, rejected)
	}
}

func TestRank_MustHold8_UnplayableCandidatesAreRejectedBeforeRanking(t *testing.T) {
	track := matching.RankTrack{Title: "Drinking in L.A.", Artist: "Bran Van 3000", ExpectedSeconds: 240}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"sc:drm",
			downloadtest.WithTitle("Drinking in L.A."),
			downloadtest.WithUnplayable("drm"),
		),
		downloadtest.Candidate(
			"sc:preview",
			downloadtest.WithTitle("Drinking in L.A."),
			downloadtest.WithUnplayable("preview"),
		),
		downloadtest.Candidate("sc:ok", downloadtest.WithTitle("Drinking in L.A.")),
	}

	ranked, rejected := rank(track, candidates...)

	if len(ranked) != 1 || ranked[0].URL != "sc:ok" {
		t.Fatalf("ranked = %v, want only the playable candidate so the downloader never sees the others", ranked)
	}
	if len(rejected) != 2 || rejected[0].Stage != matching.StageDRM || rejected[1].Stage != matching.StagePreview {
		t.Fatalf("rejected = %v, want drm then preview", rejected)
	}
}

func TestUnrequestedQualifiers_FullwidthBracketsGetTheSameVetoAsAscii(t *testing.T) {
	wantVeto, _ := matching.UnrequestedQualifiers("Song", "Artist", "Artist - Song [Slowed]")
	veto, qualifiers := matching.UnrequestedQualifiers("Song", "Artist", "Artist - Song ［Ｓｌｏｗｅｄ］")
	assertLabels(t, "veto", veto, wantVeto)
	assertLabels(t, "qualifiers", qualifiers, nil)
	if len(veto) == 0 {
		t.Fatal("veto is empty, want the slowed qualifier")
	}
}

func TestUnrequestedQualifiers_TitleWithoutBracketHasNoVeto(t *testing.T) {
	veto, qualifiers := matching.UnrequestedQualifiers("Song", "Artist", "Artist - Song")
	assertLabels(t, "veto", veto, nil)
	assertLabels(t, "qualifiers", qualifiers, nil)
}

func TestRank_AnArtTrackIsResolvedByItsKind(t *testing.T) {
	track := matching.RankTrack{Title: "Matches", Artist: "Tezzus", ExpectedSeconds: 180}
	weak := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=weakAAAAAAA",
		downloadtest.WithTitle("Unrelated Words"),
		downloadtest.WithDuration(180),
	)

	art := weak
	art.Kind = core.KindOfficialAudio
	if got := best(track, art); got == nil || got.URL != art.URL {
		t.Errorf("selected %v, want the art track: its kind skips the identity gate", got)
	}

	upload := weak
	upload.Kind = core.KindUpload
	if got := best(track, upload); got != nil {
		t.Errorf("selected %v, want nothing: an upload goes through the identity gate", got)
	}
}

func TestRank_AnExplicitResolvedTrackBeatsACloserCleanOne(t *testing.T) {
	track := matching.RankTrack{Title: "Matches", Artist: "Tezzus", ExpectedSeconds: 180}
	clean := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=cleanAAAAAA",
		downloadtest.WithTitle("Matches"),
		downloadtest.WithDuration(180),
		downloadtest.WithKind(core.KindOfficialAudio),
	)
	explicit := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=explicitAAA",
		downloadtest.WithTitle("Matches"),
		downloadtest.WithDuration(182),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithExplicit(true),
	)

	if got := best(track, clean, explicit); got == nil || got.URL != explicit.URL {
		t.Fatalf("selected %v, want the explicit track even though the clean one is closer in length", got)
	}
}

func TestRank_TheCatalogExplicitFlagPicksTheTwin(t *testing.T) {
	clean := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=cleanAAAAAA",
		downloadtest.WithTitle("Matches"),
		downloadtest.WithDuration(182),
		downloadtest.WithKind(core.KindOfficialAudio),
	)
	explicit := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=explicitAAA",
		downloadtest.WithTitle("Matches"),
		downloadtest.WithDuration(180),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithExplicit(true),
	)
	yes, no := true, false
	tests := []struct {
		name    string
		catalog *bool
		want    string
	}{
		{"clean catalog flag picks the clean twin", &no, clean.URL},
		{"explicit catalog flag picks the explicit twin", &yes, explicit.URL},
		{"no catalog flag prefers explicit", nil, explicit.URL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track := matching.RankTrack{Title: "Matches", Artist: "Tezzus", ExpectedSeconds: 180, CatalogExplicit: tt.catalog}
			if got := best(track, explicit, clean); got == nil || got.URL != tt.want {
				t.Fatalf("selected %v, want %s", got, tt.want)
			}
		})
	}
}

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

func TestUnrequestedQualifiers_ReleaseVariantsAreQualifiers(t *testing.T) {
	vetoed := map[string]string{
		"Song (Acoustic)":    "acoustic",
		"Song (Demo)":        "demo",
		"Song (Re-Recorded)": "re-recorded",
		"Song [Acoustic]":    "acoustic",
	}
	for title, label := range vetoed {
		veto, qualifiers := matching.UnrequestedQualifiers("Song", "Artist", title)
		assertLabels(t, title+" veto", veto, []string{label})
		assertLabels(t, title+" qualifiers", qualifiers, nil)
	}
	for _, title := range []string{"Song (Remastered)", "Song (2011 Remaster)"} {
		veto, qualifiers := matching.UnrequestedQualifiers("Song", "Artist", title)
		assertLabels(t, title+" veto", veto, nil)
		assertLabels(t, title+" qualifiers", qualifiers, nil)
	}
	veto, _ := matching.UnrequestedQualifiers("Song (Acoustic)", "Artist", "Song (Acoustic)")
	assertLabels(t, "requested acoustic veto", veto, nil)
}

func TestRank_RejectsPlainlyTitledAcousticAndDemoUploads(t *testing.T) {
	track := matching.RankTrack{Title: "Sunglasses at Night", Artist: "Corey Hart", ExpectedSeconds: 233}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://www.youtube.com/watch?v=acousticUp1",
			downloadtest.WithTitle("Sunglasses at Night (Acoustic)"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(233),
			downloadtest.WithCategories([]string{"Music"}),
		),
		downloadtest.Candidate(
			"https://www.youtube.com/watch?v=demoUpload1",
			downloadtest.WithTitle("Sunglasses at Night (Demo)"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(233),
			downloadtest.WithCategories([]string{"Music"}),
		),
		downloadtest.Candidate(
			"https://www.youtube.com/watch?v=masterUp001",
			downloadtest.WithTitle("Sunglasses at Night"),
			downloadtest.WithChannel("Corey Hart"),
			downloadtest.WithDuration(232),
			downloadtest.WithCategories([]string{"Music"}),
		),
	}

	ranked, rejected := rank(track, candidates...)

	if len(ranked) != 1 || ranked[0].URL != "https://www.youtube.com/watch?v=masterUp001" {
		t.Fatalf("ranked = %v, want only the master", ranked)
	}
	if len(rejected) != 2 || rejected[0].Reason != "unrequested acoustic" || rejected[1].Reason != "unrequested demo" {
		t.Fatalf("rejected = %+v, want acoustic and demo qualifier rejections", rejected)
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

func TestRankCandidates_TheUsersPickGoesBeforeTheArtTrack(t *testing.T) {
	track := matching.RankTrack{Title: "Murder On The Dancefloor", Artist: "Sophie Ellis-Bextor", ExpectedSeconds: 230}
	artTrack := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=RCtTDJgxPDA",
		downloadtest.WithTitle("Murder On The Dancefloor"),
		downloadtest.WithDuration(232),
		downloadtest.WithArtists([]string{"Sophie Ellis-Bextor"}),
		downloadtest.WithKind(core.KindOfficialAudio),
	)
	pickedUpload := downloadtest.Candidate(
		"https://soundcloud.com/sophie-ellis-bextor-official/murder-on-the-dancefloor-album",
		downloadtest.WithTitle("Murder On The Dancefloor"),
		downloadtest.WithArtists([]string{"Sophie Ellis-Bextor"}),
		downloadtest.WithKind(core.KindCatalogPin),
	)
	catalogVideo := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=Zv6M1xG4T0w",
		downloadtest.WithTitle("Murder On The Dancefloor"),
		downloadtest.WithArtists([]string{"Sophie Ellis-Bextor"}),
		downloadtest.WithKind(core.KindPinnedVideo),
	)
	tests := []struct {
		name       string
		candidates []core.AudioCandidate
		wantFirst  string
	}{
		{"pick listed after the art track", []core.AudioCandidate{artTrack, pickedUpload}, pickedUpload.URL},
		{"pick listed before the art track", []core.AudioCandidate{pickedUpload, artTrack}, pickedUpload.URL},
		{"a pinned video stays behind the art track", []core.AudioCandidate{catalogVideo, artTrack}, artTrack.URL},
		{"pick still first beside a pinned video and an art track", []core.AudioCandidate{artTrack, catalogVideo, pickedUpload}, pickedUpload.URL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ranked, _ := rank(track, tt.candidates...)
			if len(ranked) != len(tt.candidates) {
				t.Fatalf("ranked %d candidates, want all %d", len(ranked), len(tt.candidates))
			}
			if ranked[0].URL != tt.wantFirst {
				t.Errorf("first = %q, want %q", ranked[0].URL, tt.wantFirst)
			}
		})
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

func TestRank_AnArtistChannelUploadOutranksAnEqualReupload(t *testing.T) {
	track := matching.RankTrack{Title: "Blinding Lights", Artist: "The Weeknd", ExpectedSeconds: 200}
	reupload := downloadtest.Candidate(
		"https://www.youtube.com/watch?v=aaaaaaaaaaa",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("RandomUploader"),
		downloadtest.WithDuration(200),
		downloadtest.WithKind(core.KindUpload),
	)
	artist := downloadtest.Candidate(
		"https://www.youtube.com/watch?v=zzzzzzzzzzz",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd"),
		downloadtest.WithDuration(200),
		downloadtest.WithKind(core.KindUpload),
	)

	got := best(track, reupload, artist)
	if got == nil || got.URL != artist.URL {
		t.Fatalf("selected %v, want the upload from the artist's own channel over an equal re-upload", got)
	}
}

func TestRank_RejectsRerecordingTitleTheTrackDoesNotCarry(t *testing.T) {
	track := matching.RankTrack{Title: "It's Only Love", Artist: "Bryan Adams", ExpectedSeconds: 195}
	for _, title := range []string{
		"It's Only Love (Classic Version)",
		"It's Only Love (Taylor's Version)",
		"It's Only Love (Re-Recorded)",
		"It's Only Love (Re-Recording)",
	} {
		for _, kind := range []core.CandidateKind{core.KindOfficialAudio, core.KindUpload} {
			c := downloadtest.Candidate(
				"https://music.youtube.com/watch?v=Ml2N72dMv_8",
				downloadtest.WithTitle(title),
				downloadtest.WithDuration(194),
				downloadtest.WithKind(kind),
				downloadtest.WithArtists([]string{"Bryan Adams"}),
				downloadtest.WithChannel("Bryan Adams - Topic"),
			)
			ranked, rejected := rank(track, c)
			if len(ranked) != 0 || len(rejected) != 1 || rejected[0].Stage != matching.StageQualifier || rejected[0].Reason != "unrequested re-recorded" {
				t.Errorf("%q kind %q: ranked=%d rejected=%+v", title, kind, len(ranked), rejected)
			}
		}
	}
}

func TestRank_RanksRerecordingWhenTrackCarriesIt(t *testing.T) {
	track := matching.RankTrack{Title: "It’s Only Love (classic version)", Artist: "Bryan Adams", ExpectedSeconds: 194}
	c := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=Ml2N72dMv_8",
		downloadtest.WithTitle("It's Only Love (Classic Version)"),
		downloadtest.WithDuration(194),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithArtists([]string{"Bryan Adams"}),
		downloadtest.WithChannel("Bryan Adams - Topic"),
	)
	ranked, rejected := rank(track, c)
	if len(ranked) != 1 || len(rejected) != 0 {
		t.Errorf("ranked=%d rejected=%+v", len(ranked), rejected)
	}
}

func TestRank_TheUsersOwnPickIsStillRefusedWhenItIsARerecording(t *testing.T) {
	track := matching.RankTrack{Title: "It's Only Love", Artist: "Bryan Adams", ExpectedSeconds: 195}
	for _, kind := range []core.CandidateKind{core.KindCatalogPin, core.KindPinnedVideo} {
		c := downloadtest.Candidate(
			"https://music.youtube.com/watch?v=pin",
			downloadtest.WithTitle("It's Only Love (Classic Version)"),
			downloadtest.WithDuration(194),
			downloadtest.WithKind(kind),
			downloadtest.WithArtists([]string{"Bryan Adams"}),
			downloadtest.WithChannel("Bryan Adams - Topic"),
		)
		ranked, rejected := rank(track, c)
		if len(ranked) != 0 || len(rejected) != 1 || rejected[0].Stage != matching.StageQualifier || rejected[0].Reason != "unrequested re-recorded" {
			t.Errorf("kind %q: ranked=%d rejected=%+v, want one re-recorded qualifier rejection", kind, len(ranked), rejected)
		}
	}
}

func TestRank_RerecordingPhraseIsRefusedWhateverItsCaseApostropheOrBracket(t *testing.T) {
	track := matching.RankTrack{Title: "Love Story", Artist: "Taylor Swift", ExpectedSeconds: 235}
	for _, title := range []string{
		"Love Story (Taylor’s Version)",
		"Love Story (TAYLOR'S VERSION)",
		"Love Story [Taylors Version]",
		"Love Story - Taylor's Version",
		"Love Story (classic version)",
		"Love Story (RE-RECORDING)",
		"Love Story （Taylor's Version）",
	} {
		c := downloadtest.Candidate(
			"https://music.youtube.com/watch?v=x",
			downloadtest.WithTitle(title),
			downloadtest.WithDuration(235),
			downloadtest.WithKind(core.KindOfficialAudio),
			downloadtest.WithArtists([]string{"Taylor Swift"}),
			downloadtest.WithChannel("Taylor Swift - Topic"),
		)
		ranked, rejected := rank(track, c)
		if len(ranked) != 0 || len(rejected) != 1 || rejected[0].Reason != "unrequested re-recorded" {
			t.Errorf("%q: ranked=%d rejected=%+v, want it refused as re-recorded", title, len(ranked), rejected)
		}
	}
}

func TestRank_ClassicOrVersionAloneIsNotARerecording(t *testing.T) {
	cases := []struct{ track, candidate string }{
		{"Classic Man", "Classic Man"},
		{"Classical Gas", "Classical Gas"},
		{"Classic", "Classic"},
		{"Version", "Version"},
		{"It's Only Love", "It's Only Love (Remastered 2014)"},
		{"It's Only Love", "It's Only Love (Album Version)"},
		{"It's Only Love", "It's Only Love (Classic)"},
		{"Classic Rock Version Of Me", "Classic Rock Version Of Me"},
	}
	for _, c := range cases {
		track := matching.RankTrack{Title: c.track, Artist: "Bryan Adams", ExpectedSeconds: 195}
		cand := downloadtest.Candidate(
			"https://music.youtube.com/watch?v=y",
			downloadtest.WithTitle(c.candidate),
			downloadtest.WithDuration(195),
			downloadtest.WithKind(core.KindOfficialAudio),
			downloadtest.WithArtists([]string{"Bryan Adams"}),
			downloadtest.WithChannel("Bryan Adams - Topic"),
		)
		ranked, rejected := rank(track, cand)
		for _, r := range rejected {
			if r.Reason == "unrequested re-recorded" {
				t.Errorf("track %q candidate %q: refused as re-recorded", c.track, c.candidate)
			}
		}
		if len(ranked) != 1 {
			t.Errorf("track %q candidate %q: ranked=%d rejected=%+v, want it ranked", c.track, c.candidate, len(ranked), rejected)
		}
	}
}

func TestRank_RerecordingPhraseOnlyInChannelOrAlbumDoesNotRefuseTheCandidate(t *testing.T) {
	track := matching.RankTrack{Title: "It's Only Love", Artist: "Bryan Adams", ExpectedSeconds: 195}
	c := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=z",
		downloadtest.WithTitle("It's Only Love"),
		downloadtest.WithDuration(195),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithArtists([]string{"Bryan Adams"}),
		downloadtest.WithChannel("Taylor's Version Archive"),
		downloadtest.WithAlbum("Classic Version Hits"),
	)
	ranked, rejected := rank(track, c)
	if len(ranked) != 1 || len(rejected) != 0 {
		t.Errorf("ranked=%d rejected=%+v, want the plainly titled candidate ranked", len(ranked), rejected)
	}
}

func TestRank_TrackTitledAsATaylorsVersionAcceptsEitherApostrophe(t *testing.T) {
	track := matching.RankTrack{Title: "Love Story (Taylor's Version)", Artist: "Taylor Swift", ExpectedSeconds: 235}
	c := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=tv",
		downloadtest.WithTitle("Love Story (Taylor’s Version)"),
		downloadtest.WithDuration(235),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithArtists([]string{"Taylor Swift"}),
		downloadtest.WithChannel("Taylor Swift - Topic"),
	)
	ranked, rejected := rank(track, c)
	if len(ranked) != 1 || len(rejected) != 0 {
		t.Errorf("ranked=%d rejected=%+v, want the Taylor's Version ranked", len(ranked), rejected)
	}
}

func TestRank_RefusingTheRerecordingStillRanksTheOriginalBesideIt(t *testing.T) {
	track := matching.RankTrack{Title: "It's Only Love", Artist: "Bryan Adams", ExpectedSeconds: 195}
	candidates := []core.AudioCandidate{
		downloadtest.Candidate(
			"https://music.youtube.com/watch?v=classic",
			downloadtest.WithTitle("It's Only Love (Classic Version)"),
			downloadtest.WithDuration(194),
			downloadtest.WithKind(core.KindOfficialAudio),
			downloadtest.WithArtists([]string{"Bryan Adams"}),
			downloadtest.WithChannel("Bryan Adams - Topic"),
		),
		downloadtest.Candidate(
			"https://www.youtube.com/watch?v=original",
			downloadtest.WithTitle("It's Only Love"),
			downloadtest.WithDuration(195),
			downloadtest.WithChannel("Bryan Adams"),
			downloadtest.WithCategories([]string{"Music"}),
		),
	}
	ranked, rejected := rank(track, candidates...)
	if len(ranked) != 1 || ranked[0].URL != "https://www.youtube.com/watch?v=original" {
		t.Fatalf("ranked=%v, want only the original", ranked)
	}
	if len(rejected) != 1 || rejected[0].Reason != "unrequested re-recorded" {
		t.Fatalf("rejected=%+v, want the Classic Version refused as re-recorded", rejected)
	}
}

func TestRank_EveryCandidateIsRankedOrRefusedExactlyOnceWhateverTheOrder(t *testing.T) {
	titles := []string{"Song", "Song (Live)", "Song (Remix)", "Song [Instrumental]", "Other Thing", "Artist - Song"}
	channels := []string{"Artist - Topic", "ArtistVEVO", "Someone Else", ""}
	rapid.Check(t, func(t *rapid.T) {
		count := rapid.IntRange(0, 12).Draw(t, "count")
		candidates := make([]core.AudioCandidate, count)
		for i := range candidates {
			candidates[i] = downloadtest.Candidate(
				fmt.Sprintf("https://example.com/watch?v=%d", i),
				downloadtest.WithTitle(rapid.SampledFrom(titles).Draw(t, "title")),
				downloadtest.WithChannel(rapid.SampledFrom(channels).Draw(t, "channel")),
				downloadtest.WithDuration(rapid.Float64Range(60, 400).Draw(t, "duration")),
				downloadtest.WithViewCount(rapid.Int64Range(0, 1_000_000).Draw(t, "views")),
				downloadtest.WithUnplayable(rapid.SampledFrom([]string{"", "", "", core.UnplayablePreview}).Draw(t, "unplayable")),
			)
		}
		track := matching.RankTrack{Title: "Song", Artist: "Artist", ExpectedSeconds: 200}
		shuffled := rapid.Permutation(candidates).Draw(t, "shuffled")

		ranked, refused, _ := matching.Rank(track, candidates)
		rankedAgain, refusedAgain, _ := matching.Rank(track, shuffled)

		if len(ranked)+len(refused) != len(candidates) {
			t.Fatalf("%d ranked + %d refused, want %d candidates accounted for", len(ranked), len(refused), len(candidates))
		}
		if got, want := urlSet(ranked), urlSet(rankedAgain); !reflect.DeepEqual(got, want) {
			t.Fatalf("ranked set changed with the input order: %v then %v", got, want)
		}
		if got, want := refusalSet(refused), refusalSet(refusedAgain); !reflect.DeepEqual(got, want) {
			t.Fatalf("refused set changed with the input order: %v then %v", got, want)
		}
		seen := map[string]bool{}
		for _, c := range ranked {
			seen[c.URL] = true
		}
		for _, r := range refused {
			if seen[r.Candidate.URL] {
				t.Fatalf("%s is both ranked and refused", r.Candidate.URL)
			}
		}
	})
}

func urlSet(candidates []core.AudioCandidate) []string {
	out := make([]string, len(candidates))
	for i, c := range candidates {
		out[i] = c.URL
	}
	slices.Sort(out)
	return out
}

func refusalSet(refused []matching.RankRefusal) []string {
	out := make([]string, len(refused))
	for i, r := range refused {
		out[i] = r.Candidate.URL + "|" + string(r.Stage)
	}
	slices.Sort(out)
	return out
}

func song(title, artist string, length float64) matching.RankTrack {
	return matching.RankTrack{Title: title, Artist: artist, ExpectedSeconds: length}
}

func rank(track matching.RankTrack, candidates ...core.AudioCandidate) ([]core.AudioCandidate, []matching.RankRefusal) {
	ranked, refused, _ := matching.Rank(track, candidates)
	return ranked, refused
}

func best(track matching.RankTrack, candidates ...core.AudioCandidate) *core.AudioCandidate {
	ranked, _ := rank(track, candidates...)
	if len(ranked) == 0 {
		return nil
	}
	return &ranked[0]
}

func urls(candidates []core.AudioCandidate) []string {
	out := make([]string, 0, len(candidates))
	for _, c := range candidates {
		out = append(out, c.URL)
	}
	return out
}

func evaluations(t *testing.T, track matching.RankTrack, candidates ...core.AudioCandidate) []map[string]any {
	t.Helper()
	_, _, evaluated := matching.Rank(track, candidates)
	records := make([]map[string]any, 0, len(evaluated))
	for _, ev := range evaluated {
		records = append(records, map[string]any{
			"identity_score":     ev.IdentityScore,
			"metadata_rank":      ev.MetadataRank,
			"qualifier_distance": float64(ev.QualifierDistance),
			"is_topic":           ev.IsOfficial,
			"artist_match":       ev.ArtistMatch,
			"feature_match":      ev.FeatureMatch,
		})
	}
	return records
}

func evaluation(t *testing.T, track matching.RankTrack, c core.AudioCandidate) map[string]any {
	t.Helper()
	records := evaluations(t, track, c)
	if len(records) != 1 {
		t.Fatalf("evaluated %d candidates for %q, want 1", len(records), c.Title)
	}
	return records[0]
}

func number(t *testing.T, record map[string]any, key string) float64 {
	t.Helper()
	value, ok := record[key].(float64)
	if !ok {
		t.Fatalf("%s = %v, want a number in %v", key, record[key], record)
	}
	return value
}

func joinLabels(labels []string) string {
	return strings.Join(labels, "|")
}

func assertLabels(t *testing.T, name string, got, want []string) {
	t.Helper()
	if joinLabels(got) != joinLabels(want) {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestRank_MetadataRankWeighsChannelLengthCategoryAndViews(t *testing.T) {
	track := song("Song", "Someone", 200)
	vevo := downloadtest.Candidate(
		"a",
		downloadtest.WithTitle("Someone - Song"),
		downloadtest.WithChannel("LabelVEVO"),
		downloadtest.WithDuration(210),
		downloadtest.WithCategories([]string{"Comedy"}),
		downloadtest.WithViewCount(500),
	)
	popular := downloadtest.Candidate(
		"b",
		downloadtest.WithTitle("Someone - Song"),
		downloadtest.WithChannel("x"),
		downloadtest.WithViewCount(1000),
	)

	records := evaluations(t, track, vevo, popular)

	if got, want := number(t, records[0], "metadata_rank"), 0.45*0.8+0.25*0.5+0.20*0.2+0.10*0.5; !near(got, want, rankPrecision) {
		t.Errorf("metadata_rank = %v, want %v for a VEVO channel, a loose length, no music category and half the top views", got, want)
	}
}

func TestRank_LengthScoreFollowsTheTightAndLooseWindows(t *testing.T) {
	tests := []struct {
		name     string
		expected float64
		actual   float64
		want     float64
	}{
		{name: "exact match", expected: 200, actual: 200, want: 1.0},
		{name: "within tight threshold", expected: 200, actual: 202, want: 1.0},
		{name: "just past tight", expected: 200, actual: 203, want: 0.5},
		{name: "between tight and loose", expected: 200, actual: 210, want: 0.5},
		{name: "at loose boundary", expected: 200, actual: 215, want: 0.5},
		{name: "beyond loose threshold", expected: 200, actual: 216, want: 0.0},
		{name: "zero expected is unknown", expected: 0, actual: 200, want: unknownLength},
		{name: "zero actual is unknown", expected: 200, actual: 0, want: unknownLength},
		{name: "both zero is unknown", expected: 0, actual: 0, want: unknownLength},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := downloadtest.Candidate(
				"",
				downloadtest.WithTitle("Someone - Song"),
				downloadtest.WithChannel("x"),
				downloadtest.WithDuration(tt.actual),
			)
			got := (metadataRank(t, song("Song", "Someone", tt.expected), c) - channelWeight*otherChannel - categoryWeight*noMusic - viewsWeight*unknownViews) / lengthWeight
			if !near(got, tt.want, scorePrecision) {
				t.Errorf("length score for %vs against %vs = %v, want %v", tt.actual, tt.expected, got, tt.want)
			}
		})
	}
}

func TestRank_LengthScoreUsesTheConfidenceWindows(t *testing.T) {
	tests := []struct {
		name     string
		expected float64
		delta    float64
	}{
		{name: "3s off is loose", expected: 200, delta: 3},
		{name: "tight edge", expected: 200, delta: 2},
		{name: "flat loose edge", expected: 200, delta: 15},
		{name: "past flat loose edge", expected: 200, delta: 16},
		{name: "400s track 25s off is loose", expected: 400, delta: 25},
		{name: "400s track at fractional edge", expected: 400, delta: 28},
		{name: "400s track past fractional edge", expected: 400, delta: 29},
	}
	lengthScoreOf := map[float64]float64{0.4: 1.0, 0.3: 0.5, 0.2: 0.0}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			confidence := matching.ScoreConfidence(core.AcquisitionEvidence{Channel: matching.ChannelOther, DurationDeltaSeconds: &tt.delta}, tt.expected)
			want, known := lengthScoreOf[confidence]
			if !known {
				t.Fatalf("ScoreConfidence = %v, not a length bonus this test knows", confidence)
			}
			c := downloadtest.Candidate(
				"",
				downloadtest.WithTitle("Someone - Song"),
				downloadtest.WithChannel("x"),
				downloadtest.WithDuration(tt.expected+tt.delta),
			)
			got := (metadataRank(t, song("Song", "Someone", tt.expected), c) - channelWeight*otherChannel - categoryWeight*noMusic - viewsWeight*unknownViews) / lengthWeight
			if !near(got, want, scorePrecision) {
				t.Errorf("length score %v, the confidence window implies %v", got, want)
			}
		})
	}
}

func TestRank_ChannelScoreTrustsTopicAndArtistThenVevo(t *testing.T) {
	tests := []struct {
		name      string
		artist    string
		candidate core.AudioCandidate
		want      float64
	}{
		{"topic class", "The Weeknd", downloadtest.Candidate("", downloadtest.WithChannel("The Weeknd - Topic")), 1.0},
		{"topic class without a channel", "The Weeknd", downloadtest.Candidate(
			"",
			downloadtest.WithKind(core.KindOfficialAudio),
			downloadtest.WithArtists([]string{"The Weeknd"}),
		), 1.0},
		{"artist class", "The Weeknd", downloadtest.Candidate("", downloadtest.WithChannel("TheWeeknd")), 1.0},
		{"vevo channel", "Someone Else", downloadtest.Candidate("", downloadtest.WithChannel("TheWeekndVEVO")), 0.8},
		{"vevo mixed case", "Someone Else", downloadtest.Candidate("", downloadtest.WithChannel("SomeArtistVevo")), 0.8},
		{"regular channel", "Someone Else", downloadtest.Candidate("", downloadtest.WithChannel("RandomUploader")), otherChannel},
		{"empty channel", "Someone Else", downloadtest.Candidate(""), otherChannel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.candidate.Title = "Song"
			got := (metadataRank(t, song("Song", tt.artist, 0), tt.candidate) - lengthWeight*unknownLength - categoryWeight*noMusic - viewsWeight*unknownViews) / channelWeight
			if !near(got, tt.want, scorePrecision) {
				t.Errorf("channel score for %q = %v, want %v", tt.candidate.Channel, got, tt.want)
			}
		})
	}
}

func TestRank_CategoryScoreRewardsTheMusicCategory(t *testing.T) {
	tests := []struct {
		name       string
		categories []string
		want       float64
	}{
		{name: "music category present", categories: []string{"Music"}, want: 1.0},
		{name: "music among others", categories: []string{"Entertainment", "Music"}, want: 1.0},
		{name: "no music category", categories: []string{"Education", "Howto & Style"}, want: noMusic},
		{name: "empty categories", categories: []string{}, want: noMusic},
		{name: "nil categories", categories: nil, want: noMusic},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := downloadtest.Candidate(
				"",
				downloadtest.WithTitle("Someone - Song"),
				downloadtest.WithChannel("x"),
				downloadtest.WithCategories(tt.categories),
			)
			got := (metadataRank(t, song("Song", "Someone", 0), c) - channelWeight*otherChannel - lengthWeight*unknownLength - viewsWeight*unknownViews) / categoryWeight
			if !near(got, tt.want, scorePrecision) {
				t.Errorf("category score for %v = %v, want %v", tt.categories, got, tt.want)
			}
		})
	}
}

func TestRank_ViewScoreIsAShareOfTheMostViewedCandidate(t *testing.T) {
	tests := []struct {
		name  string
		views []int64
		want  float64
	}{
		{name: "the most viewed", views: []int64{1000, 500}, want: 1.0},
		{name: "half the most viewed", views: []int64{500, 1000}, want: 0.5},
		{name: "no views anywhere is unknown", views: []int64{0, 0}, want: unknownViews},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var candidates []core.AudioCandidate
			for i, views := range tt.views {
				candidates = append(candidates, downloadtest.Candidate(
					string(rune('a'+i)),
					downloadtest.WithTitle("Someone - Song"),
					downloadtest.WithChannel("x"),
					downloadtest.WithViewCount(views),
				))
			}
			records := evaluations(t, song("Song", "Someone", 0), candidates...)
			got := (number(t, records[0], "metadata_rank") - channelWeight*otherChannel - lengthWeight*unknownLength - categoryWeight*noMusic) / viewsWeight
			if !near(got, tt.want, scorePrecision) {
				t.Errorf("view score = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRank_IdentityScoreRewardsArtistAndTitleAndDiscountsTitleOnly(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		artist    string
		candidate string
		wantAbove float64
		wantBelow float64
	}{
		{name: "exact artist+title match", title: "Blinding Lights", artist: "The Weeknd", candidate: "The Weeknd - Blinding Lights", wantAbove: 80},
		{name: "title only match is penalized", title: "Die Hard", artist: "Dr. Dre", candidate: "DIE HARD", wantBelow: 65},
		{name: "correct artist+title beats wrong artist", title: "Die Hard", artist: "Dr. Dre", candidate: "Dr. Dre - Die Hard", wantAbove: 80},
		{name: "unrelated candidate scores very low", title: "HUMBLE.", artist: "Kendrick Lamar", candidate: "Cooking Tutorial Episode 47", wantBelow: 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := number(t, evaluation(t, song(tt.title, tt.artist, 0), downloadtest.Candidate("", downloadtest.WithTitle(tt.candidate))), "identity_score")
			if tt.wantAbove > 0 && score < tt.wantAbove {
				t.Errorf("identity_score = %.1f, want >= %.1f", score, tt.wantAbove)
			}
			if tt.wantBelow > 0 && score >= tt.wantBelow {
				t.Errorf("identity_score = %.1f, want < %.1f", score, tt.wantBelow)
			}
		})
	}
}

func TestRank_ANameInTheTitleBracketsCountsAsTheTitle(t *testing.T) {
	track := song("Freestyle (Stevie Wonder Version 1)", "Lil Uzi Vert", 0)
	named := downloadtest.Candidate(
		"yt:stevie",
		downloadtest.WithTitle("Lil Uzi Vert - Stevie Wonder (CDQ)"),
		downloadtest.WithChannel("uzi leaks"),
	)
	other := downloadtest.Candidate(
		"yt:other",
		downloadtest.WithTitle("Lil Uzi Vert - Never Question God"),
		downloadtest.WithChannel("Rap Luxury"),
	)

	ranked, refused := rank(track, named, other)

	if len(ranked) != 1 || ranked[0].URL != "yt:stevie" {
		t.Fatalf("ranked = %v, want only the upload named after the bracketed name", urls(ranked))
	}
	if len(refused) != 1 || refused[0].Candidate.URL != "yt:other" || refused[0].Stage != matching.StageIdentity {
		t.Fatalf("refused = %+v, want an identity refusal for the other track", refused)
	}
}

func TestRank_ABracketThatDoesNotNameTheTrackLeavesTheIdentityScoreAlone(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		bare      string
		candidate string
	}{
		{name: "a remix credit", title: "Bad Day (Drake Remix)", bare: "Bad Day", candidate: "Some Artist - Drake"},
		{name: "a feature credit", title: "Bad Day (feat. Drake)", bare: "Bad Day", candidate: "Some Artist - Drake"},
		{name: "a re-recording", title: "Bad Day (Taylor's Version)", bare: "Bad Day", candidate: "Some Artist - Taylors"},
		{name: "a live recording", title: "Bad Day (Live at Wembley)", bare: "Bad Day", candidate: "Some Artist - Wembley"},
		{name: "an intro", title: "Bad Day (Intro)", bare: "Bad Day", candidate: "Some Artist - Intro"},
		{name: "an interlude", title: "Bad Day (Interlude)", bare: "Bad Day", candidate: "Some Artist - Interlude"},
		{name: "a part number", title: "Bad Day (Part 2)", bare: "Bad Day", candidate: "Some Artist - Part 2"},
		{name: "a clean edit", title: "Bad Day (Clean)", bare: "Bad Day", candidate: "Some Artist - Clean"},
		{name: "an explicit edit", title: "Bad Day (Explicit)", bare: "Bad Day", candidate: "Some Artist - Explicit"},
		{name: "a diss", title: "Bad Day (Drake Diss)", bare: "Bad Day", candidate: "Some Artist - Drake Diss"},
		{name: "a with credit", title: "Bad Day (with Drake)", bare: "Bad Day", candidate: "Some Artist - Drake"},
		{name: "a producer credit", title: "Bad Day (prod. Metro Boomin)", bare: "Bad Day", candidate: "Some Artist x Metro Boomin - Type Shit"},
		{name: "a placeholder with a producer credit", title: "Freestyle (prod. Metro Boomin)", bare: "Freestyle", candidate: "Some Artist x Metro Boomin - Type Shit"},
		{name: "a placeholder with a with credit", title: "Untitled (with Drake)", bare: "Untitled", candidate: "Some Artist - Drake"},
		{name: "a placeholder naming a placeholder", title: "Untitled (Freestyle)", bare: "Untitled", candidate: "Some Artist - Freestyle"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := downloadtest.Candidate("yt:other", downloadtest.WithTitle(tt.candidate), downloadtest.WithChannel("someone"))

			withBracket := number(t, evaluation(t, song(tt.title, "Some Artist", 0), c), "identity_score")
			without := number(t, evaluation(t, song(tt.bare, "Some Artist", 0), c), "identity_score")

			if withBracket != without {
				t.Fatalf("identity_score = %v with the bracket, %v without: this bracket does not name the track", withBracket, without)
			}
		})
	}
}

func TestRank_AnUploadNamedAfterADescriptiveBracketIsRefused(t *testing.T) {
	track := song("Song (Intro)", "Drake", 0)
	wrong := downloadtest.Candidate("yt:wrong", downloadtest.WithTitle("Drake - Intro"), downloadtest.WithChannel("someone"))

	ranked, refused := rank(track, wrong)

	if len(ranked) != 0 || len(refused) != 1 || refused[0].Stage != matching.StageIdentity {
		t.Fatalf("ranked = %v refused = %+v, want an identity refusal: (Intro) describes the track, it is not its name", urls(ranked), refused)
	}
}

func TestRank_AnExactTitleWithoutTheArtistSitsOnTheIdentityGateAndPasses(t *testing.T) {
	track := song("Song", "Someone With A Long Name", 200)
	c := downloadtest.Candidate(
		"https://x.example/song",
		downloadtest.WithTitle("Song"),
		downloadtest.WithChannel("RandomUploader"),
	)

	if got := number(t, evaluation(t, track, c), "identity_score"); got != 60 {
		t.Fatalf("identity_score = %v, want exactly the 60 gate: a full title-only match scores 100 times 0.6", got)
	}
	ranked, refused := rank(track, c)
	if len(ranked) != 1 || len(refused) != 0 {
		t.Fatalf("ranked = %v refused = %+v, want a score on the gate to pass it", urls(ranked), refused)
	}
}

func TestRank_BelowTheIdentityGateTheRefusalNamesTheScore(t *testing.T) {
	c := downloadtest.Candidate(
		"yt:cooking",
		downloadtest.WithTitle("Cooking Tutorial Episode 47"),
		downloadtest.WithChannel("CookingChannel"),
	)

	track := song("Save Your Tears", "The Weeknd", 215)
	_, refused := rank(track, c)

	if len(refused) != 1 || refused[0].Stage != matching.StageIdentity || refused[0].Candidate.URL != "yt:cooking" {
		t.Fatalf("refused = %+v, want one identity refusal for yt:cooking", refused)
	}
	score := number(t, evaluation(t, track, c), "identity_score")
	if want := fmt.Sprintf("identity %.0f below threshold 60", score); refused[0].Reason != want {
		t.Errorf("reason = %q, want %q", refused[0].Reason, want)
	}
}

func TestRank_EvaluationCarriesScoresAndTheCandidate(t *testing.T) {
	track := matching.RankTrack{Title: "Song", Artist: "Artist", ExpectedSeconds: 200}
	c := downloadtest.Candidate(
		"",
		downloadtest.WithSource("youtube"),
		downloadtest.WithTitle("Song"),
		downloadtest.WithChannel("Artist - Topic"),
		downloadtest.WithDuration(200),
		downloadtest.WithViewCount(50),
		downloadtest.WithCategories([]string{"Music"}),
	)

	_, _, evaluated := matching.Rank(track, []core.AudioCandidate{c})

	if len(evaluated) != 1 {
		t.Fatalf("evaluated %d candidates, want 1", len(evaluated))
	}
	got := evaluated[0]
	if got.Candidate.Title != "Song" || got.Candidate.Channel != "Artist - Topic" || got.Candidate.Source != "youtube" {
		t.Errorf("candidate = %+v, want the one ranked", got.Candidate)
	}
	if got.IdentityScore != 60 || got.MetadataRank != 1 || got.QualifierDistance != 0 {
		t.Errorf("scores = %v/%v/%v, want 60/1/0", got.IdentityScore, got.MetadataRank, got.QualifierDistance)
	}
	if !got.IsOfficial || !got.ArtistMatch || !got.FeatureMatch {
		t.Errorf("flags topic/artist/feature = %v/%v/%v, want all true", got.IsOfficial, got.ArtistMatch, got.FeatureMatch)
	}
}

func TestRank_AnUnplayableRefusalKeepsTheReasonTextThatIsStored(t *testing.T) {
	for _, unplayable := range []string{"drm", "preview"} {
		candidate := downloadtest.Candidate("https://soundcloud.com/a/b", downloadtest.WithTitle("Song"), downloadtest.WithUnplayable(unplayable))

		_, refused, _ := matching.Rank(song("Song", "Artist", 200), []core.AudioCandidate{candidate})

		if len(refused) != 1 || refused[0].Reason != "soundcloud "+unplayable || string(refused[0].Stage) != unplayable {
			t.Errorf("refused = %+v, want stage %q and reason %q", refused, unplayable, "soundcloud "+unplayable)
		}
	}
}

func TestStoredWords_KeepTheTextThatRowsHold(t *testing.T) {
	stored := map[string]string{
		"art_track": string(core.OfficialAudio), "official_video": string(core.OfficialVideo), "label_upload": string(core.LabelUpload),
		"fan_upload": string(core.FanUpload), "user_upload": string(core.UserUpload), "pinned_video": string(core.KindPinnedVideo),
		"topic": matching.ChannelOfficial, "artist": matching.ChannelArtist, "other": matching.ChannelOther,
		"hard": string(matching.VerdictHard), "soft": string(matching.VerdictSoft), "other_version": string(matching.VerdictOtherVersion),
		"different_song": string(matching.VerdictDifferentSong), "unknown": string(matching.VerdictUnknown), "contradicted": string(matching.VerdictContradicted),
	}
	for want, got := range stored {
		if got != want {
			t.Errorf("stored word = %q, want %q", got, want)
		}
	}
	if core.KindOfficialAudio != "art_track" || matching.RulingProven != "proven" || matching.RulingLikely != "likely" {
		t.Error("a candidate kind or a judge's word changed its text, want it as rows and logs hold it")
	}
}

func TestRank_UnplayableCandidatesAreNotEvaluated(t *testing.T) {
	track := song("Song", "Artist", 200)
	drm := downloadtest.Candidate("", downloadtest.WithTitle("Song"), downloadtest.WithUnplayable("drm"))

	_, refused, evaluated := matching.Rank(track, []core.AudioCandidate{drm})

	if len(evaluated) != 0 || len(refused) != 1 {
		t.Fatalf("evaluated %d, refused %d, want 0 and 1", len(evaluated), len(refused))
	}
}

func TestRank_EvaluationRoundsScores(t *testing.T) {
	track := song("Blinding Lights", "The Weeknd", 200)
	c := downloadtest.Candidate(
		"",
		downloadtest.WithTitle("The Weeknd - Blinding Light"),
		downloadtest.WithChannel("LabelVEVO"),
		downloadtest.WithDuration(210),
		downloadtest.WithCategories([]string{"Comedy"}),
		downloadtest.WithViewCount(1),
	)

	record := evaluation(t, track, c)

	identity := number(t, record, "identity_score")
	if identity != math.Round(identity*10)/10 || identity < 90 || identity >= 100 {
		t.Errorf("identity_score = %v, want a near match rounded to one decimal", identity)
	}
	if got, want := number(t, record, "metadata_rank"), 0.45*0.8+0.25*0.5+0.20*0.2+0.10*1.0; got != math.Round(want*1000)/1000 {
		t.Errorf("metadata_rank = %v, want %v rounded to three decimals", got, want)
	}
}

func TestRank_ArtistMatchesAChannelByItsWholeName(t *testing.T) {
	tests := []struct {
		artist  string
		channel string
		want    bool
	}{
		{"The Weeknd", "The Weeknd - Topic", true},
		{"Kendrick Lamar", "Kendrick Lamar - Topic", true},
		{"Dr. Dre", "Kendrick Lamar - Topic", false},
		{"Post Malone", "Post Malone - Topic", true},
		{"Post Malone", "Mac Miller - Topic", false},
		{"The Weeknd", "TheWeekndVEVO", true},
		{"Eve", "Eve Official", true},
		{"Bad Bunny", "RandomUploader", false},
		{"!!!", "Random - Topic", false},
		{"!!!", "", false},
		{"???", "TheWeekndVEVO", false},
		{"", "x", false},
	}
	for _, tt := range tests {
		t.Run(tt.artist+"_"+tt.channel, func(t *testing.T) {
			c := downloadtest.Candidate(
				"",
				downloadtest.WithTitle("Song"),
				downloadtest.WithChannel(tt.channel),
				downloadtest.WithKind(core.KindUpload),
			)
			if got := evaluation(t, song("Song", tt.artist, 0), c)["artist_match"]; got != tt.want {
				t.Errorf("artist_match(%q, %q) = %v, want %v", tt.artist, tt.channel, got, tt.want)
			}
		})
	}
}

func TestRank_ACreditedKindMatchesTheArtistByItsCredits(t *testing.T) {
	tests := []struct {
		name string
		kind core.CandidateKind
		want bool
	}{
		{"credited art track", core.KindOfficialAudio, true},
		{"credited pinned video", core.KindPinnedVideo, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			credited := downloadtest.Candidate(
				"",
				downloadtest.WithTitle("Song"),
				downloadtest.WithChannel("Somewhere"),
				downloadtest.WithKind(tt.kind),
				downloadtest.WithArtists([]string{"Artist"}),
			)
			if got := evaluation(t, song("Song", "Artist", 0), credited)["artist_match"]; got != tt.want {
				t.Errorf("artist_match = %v, want %v", got, tt.want)
			}
			uncredited := downloadtest.Candidate(
				"",
				downloadtest.WithTitle("Song"),
				downloadtest.WithChannel("Artist"),
				downloadtest.WithKind(tt.kind),
				downloadtest.WithArtists([]string{"Someone Else"}),
			)
			if got := evaluation(t, song("Song", "Artist", 0), uncredited)["artist_match"]; got != false {
				t.Errorf("artist_match for an uncredited %s on the artist's channel = %v, want false", tt.kind, got)
			}
		})
	}
}

func TestRank_IsOfficialFollowsTheChannelClass(t *testing.T) {
	tests := []struct {
		channel string
		want    bool
	}{
		{"Artist - Topic", true},
		{"ArtistVEVO", false},
		{"Topic - Artist", false},
		{"", false},
	}
	for _, tt := range tests {
		c := downloadtest.Candidate("", downloadtest.WithTitle("Song"), downloadtest.WithChannel(tt.channel))
		if got := evaluation(t, song("Song", "Artist", 0), c)["is_topic"]; got != tt.want {
			t.Errorf("is_topic for %q = %v, want %v", tt.channel, got, tt.want)
		}
	}
}
