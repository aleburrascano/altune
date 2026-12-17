package service_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"testing"

	"pgregory.net/rapid"
)

const (
	channelTopic  = "topic"
	channelArtist = "artist"
	channelOther  = "other"

	confidenceFloor = 0.5
)

func TestSourceKindOf(t *testing.T) {
	cases := []struct {
		name    string
		kind    domain.CandidateKind
		omv     bool
		channel string
		want    domain.SourceKind
	}{
		{"art track", domain.KindArtTrack, false, channelOther, domain.ArtTrack},
		{"observed official video", domain.KindPinnedVideo, true, channelOther, domain.OfficialVideo},
		{"pinned video of an unknown type is not official", domain.KindPinnedVideo, false, channelTopic, domain.FanUpload},
		{"upload from the artist's channel", domain.KindUpload, false, channelArtist, domain.LabelUpload},
		{"upload from a topic channel", domain.KindUpload, false, channelTopic, domain.LabelUpload},
		{"upload from any other channel", domain.KindUpload, false, channelOther, domain.FanUpload},
		{"catalog pin is not assumed official", domain.KindCatalogPin, false, channelTopic, domain.FanUpload},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := service.SourceKindOf(downloadtest.Candidate("", downloadtest.WithKind(tc.kind), downloadtest.WithObservedOMV(tc.omv)), tc.channel); got != tc.want {
				t.Errorf("SourceKindOf = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUploaderSourceKind(t *testing.T) {
	cases := []struct {
		name, artist, channel string
		want                  domain.SourceKind
	}{
		{"the artist's own channel", "Daft Punk", "Daft Punk", domain.LabelUpload},
		{"a topic channel", "Daft Punk", "Daft Punk - Topic", domain.LabelUpload},
		{"someone else's channel", "Daft Punk", "lyrics hub", domain.FanUpload},
		{"no channel", "Daft Punk", "", domain.FanUpload},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := service.UploaderSourceKind(tc.artist, tc.channel); got != tc.want {
				t.Errorf("UploaderSourceKind = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFingerprintOf(t *testing.T) {
	cases := map[service.VerdictKind]domain.FingerprintResult{
		service.VerdictHard:          domain.FingerprintMatches,
		service.VerdictSoft:          domain.FingerprintApproximates,
		service.VerdictOtherVersion:  domain.FingerprintContradicts,
		service.VerdictDifferentSong: domain.FingerprintUnsupported,
		service.VerdictUnknown:       domain.FingerprintSilent,
		"":                           domain.FingerprintSilent,
	}
	for verdict, want := range cases {
		if got := service.FingerprintOf(verdict); got != want {
			t.Errorf("FingerprintOf(%q) = %v, want %v", verdict, got, want)
		}
	}
}

func TestScoreConfidence(t *testing.T) {
	tests := []struct {
		name  string
		e     domain.AcquisitionEvidence
		track float64
		want  float64
	}{
		{"hard", domain.AcquisitionEvidence{Verdict: "hard", AcoustIDScore: 0.97}, 204, 0.95},
		{"soft", domain.AcquisitionEvidence{Verdict: "soft", AcoustIDScore: 0.95}, 204, 0.85},
		{"hard with a low score", domain.AcquisitionEvidence{Verdict: "hard", AcoustIDScore: 0.8}, 204, 0.85},
		{"soft with a low score stays at the unknown cap", domain.AcquisitionEvidence{Verdict: "soft", AcoustIDScore: 0.8}, 204, 0.8},
		{"hard at exactly the low-score cutoff keeps full confidence", domain.AcquisitionEvidence{Verdict: "hard", AcoustIDScore: 0.92}, 204, 0.95},
		{"hard with no score recorded", domain.AcquisitionEvidence{Verdict: "hard"}, 204, 0.95},
		{"topic one second off", domain.AcquisitionEvidence{Verdict: "unknown", Channel: channelTopic, DurationDeltaSeconds: secs(1)}, 204, 0.7},
		{"other channel twenty seconds off", domain.AcquisitionEvidence{Verdict: "unknown", Channel: channelOther, DurationDeltaSeconds: secs(20)}, 204, 0.2},
		{"artist channel on the spot", domain.AcquisitionEvidence{Verdict: "unknown", Channel: channelArtist, DurationDeltaSeconds: secs(0)}, 204, 0.7},
		{"no fingerprint run", domain.AcquisitionEvidence{Channel: channelTopic, DurationDeltaSeconds: secs(-1)}, 204, 0.7},
		{"topic twenty seconds short earns no length bonus", domain.AcquisitionEvidence{Channel: channelTopic, DurationDeltaSeconds: secs(-20)}, 204, 0.5},
		{"loose duration window", domain.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(10)}, 204, 0.3},
		{"loose window grows with the track", domain.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(20)}, 400, 0.3},
		{"qualifier costs 0.2", domain.AcquisitionEvidence{Channel: channelTopic, DurationDeltaSeconds: secs(0), Qualifiers: []string{"radio edit"}}, 204, 0.5},
		{"resolved adds 0.1 and the cap holds", domain.AcquisitionEvidence{Channel: channelTopic, Resolved: true, DurationDeltaSeconds: secs(0)}, 204, 0.8},
		{"unknown length earns no length bonus", domain.AcquisitionEvidence{Verdict: "unknown", Channel: channelTopic}, 204, 0.5},
		{"never below zero", domain.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(90), Qualifiers: []string{"edit"}}, 204, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.ScoreConfidence(tt.e, tt.track); got != tt.want {
				t.Errorf("ScoreConfidence = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScoreConfidence_ALengthExactlyAtEachToleranceEarnsThatTiersBonus(t *testing.T) {
	const short, long = 204.0, 400.0
	const nudge = 0.01
	const tight, loose, none = 0.4, 0.3, 0.2
	tightEdge := domain.LengthTight.Allowance(short)
	looseSlackEdge := domain.LengthLoose.Allowance(short)
	looseFractionEdge := domain.LengthLoose.Allowance(long)
	cases := []struct {
		name  string
		delta float64
		track float64
		want  float64
	}{
		{"exactly the tight allowance long", tightEdge, short, tight},
		{"exactly the tight allowance short", -tightEdge, short, tight},
		{"just inside the tight allowance", tightEdge - nudge, short, tight},
		{"just past the tight allowance", tightEdge + nudge, short, loose},
		{"exactly the loose allowance's slack long", looseSlackEdge, short, loose},
		{"exactly the loose allowance's slack short", -looseSlackEdge, short, loose},
		{"just inside the loose allowance's slack", looseSlackEdge - nudge, short, loose},
		{"just past the loose allowance's slack", looseSlackEdge + nudge, short, none},
		{"exactly the loose allowance's share of a long track long", looseFractionEdge, long, loose},
		{"exactly the loose allowance's share of a long track short", -looseFractionEdge, long, loose},
		{"just inside the loose allowance's share of a long track", looseFractionEdge - nudge, long, loose},
		{"just past the loose allowance's share of a long track", looseFractionEdge + nudge, long, none},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := domain.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(tc.delta)}
			if got := service.ScoreConfidence(e, tc.track); got != tc.want {
				t.Errorf("ScoreConfidence(%v s off a %v s track) = %v, want %v", tc.delta, tc.track, got, tc.want)
			}
		})
	}
}

func TestScoreConfidence_RanksHardOverSoftOverEveryUnknown(t *testing.T) {
	best := service.ScoreConfidence(domain.AcquisitionEvidence{Channel: channelTopic, Resolved: true, DurationDeltaSeconds: secs(0)}, 204)
	hard := service.ScoreConfidence(domain.AcquisitionEvidence{Verdict: "hard", AcoustIDScore: 0.5}, 204)
	soft := service.ScoreConfidence(domain.AcquisitionEvidence{Verdict: "soft", AcoustIDScore: 0.5}, 204)
	if !(hard > soft && soft >= best) {
		t.Errorf("hard %v, soft %v, best unknown %v: want hard > soft >= unknown", hard, soft, best)
	}
}

type tornerWatch struct{}

func (tornerWatch) Watch(context.Context, string) (ytmsearch.Watch, error) {
	return ytmsearch.Watch{
		VideoID: "UeGkPDoLKjI",
		Title:   "Tornerò",
		Artists: []string{"I Santo California"},
		Type:    ytmsearch.VideoTypeAudioOnly,
	}, nil
}

func TestScoreConfidence_ATopicChannelTrackSixSecondsShortClearsTheFloor(t *testing.T) {
	req := domain.FindRequest{
		Title:          "Tornerò",
		Artist:         "I Santo California",
		CatalogSources: []domain.CatalogSource{{Provider: "youtube", ExternalID: "UeGkPDoLKjI"}},
	}
	found, err := youtubemusic.NewSource(nil, tornerWatch{}).Find(t.Context(), req)
	if err != nil || len(found) != 1 {
		t.Fatalf("Find = %+v, %v", found, err)
	}
	observed := domain.AcquisitionEvidence{
		Channel:              channelTopic,
		Resolved:             found[0].IsResolved(),
		DurationDeltaSeconds: secs(-6.08),
		SourceTitle:          found[0].Title,
	}

	if got := service.ScoreConfidence(observed, 245); got < confidenceFloor {
		t.Errorf("confidence = %v, want at least the %v floor", got, confidenceFloor)
	}
}

func secs(v float64) *float64 { return &v }

func TestScoreConfidence_AnUnknownVerdictScoresFromZeroToTheUnknownCap(t *testing.T) {
	lowest := domain.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(90), Qualifiers: []string{"edit"}}
	highest := domain.AcquisitionEvidence{Channel: channelTopic, Resolved: true, DurationDeltaSeconds: secs(0)}
	unknownCap := service.ScoreConfidence(domain.AcquisitionEvidence{Verdict: "soft", AcoustIDScore: 0.5}, 204)

	if got := service.ScoreConfidence(lowest, 204); got != 0 {
		t.Errorf("lowest unknown score = %v, want 0: a constant change that drops it below 0 needs the zero clamp back", got)
	}
	if got := service.ScoreConfidence(highest, 204); got != unknownCap {
		t.Errorf("highest unknown score = %v, want the unknown cap %v that a weak soft match falls to: a constant change that splits them needs the cap back", got, unknownCap)
	}
}

func drawUnmatchedEvidence(t *rapid.T) domain.AcquisitionEvidence {
	e := domain.AcquisitionEvidence{
		Verdict:  rapid.SampledFrom([]string{"", "unknown", "other_version", "different_song", "contradicted", "not-a-verdict"}).Draw(t, "verdict"),
		Channel:  rapid.SampledFrom([]string{channelTopic, channelArtist, channelOther, ""}).Draw(t, "channel"),
		Resolved: rapid.Bool().Draw(t, "resolved"),
	}
	if rapid.Bool().Draw(t, "length known") {
		e.DurationDeltaSeconds = secs(rapid.Float64Range(-600, 600).Draw(t, "delta"))
	}
	if rapid.Bool().Draw(t, "qualified") {
		e.Qualifiers = []string{"live"}
	}
	return e
}

func drawTrackSeconds(t *rapid.T) float64 {
	return rapid.Float64Range(30, 900).Draw(t, "track seconds")
}

func TestScoreConfidence_AnUnmatchedFileScoresWithinZeroAndTheUnknownCap(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		e := drawUnmatchedEvidence(t)

		if score := service.ScoreConfidence(e, drawTrackSeconds(t)); score < 0 || score > 0.8 {
			t.Fatalf("unmatched score %v for %+v, want within [0, 0.8], the unknown cap", score, e)
		}
	})
}

func TestScoreConfidence_AFingerprintMatchNeverScoresBelowAnUnmatchedFile(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		track := drawTrackSeconds(t)
		unmatched := service.ScoreConfidence(drawUnmatchedEvidence(t), track)
		verdict := rapid.SampledFrom([]string{"hard", "soft"}).Draw(t, "verdict")

		matched := service.ScoreConfidence(domain.AcquisitionEvidence{Verdict: verdict, AcoustIDScore: rapid.Float64Range(0, 1).Draw(t, "score")}, track)

		if matched < unmatched || matched > 0.95 {
			t.Fatalf("%s match scored %v against unmatched %v, want at least the unmatched score and at most 0.95", verdict, matched, unmatched)
		}
	})
}

func TestScoreConfidence_TheScoreNeverRisesAsTheLengthGapGrows(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		e, track := drawUnmatchedEvidence(t), drawTrackSeconds(t)
		near := rapid.Float64Range(0, 600).Draw(t, "gap")
		far := near + rapid.Float64Range(0, 300).Draw(t, "more off")
		sign := rapid.SampledFrom([]float64{-1, 1}).Draw(t, "sign")
		e.DurationDeltaSeconds = secs(sign * near)
		farther := e
		farther.DurationDeltaSeconds = secs(sign * far)

		if before, after := service.ScoreConfidence(e, track), service.ScoreConfidence(farther, track); after > before {
			t.Fatalf("score rose from %v to %v as the length gap grew from %v to %v", before, after, near, far)
		}
	})
}

func TestScoreConfidence_OnlyTheSizeOfTheLengthGapCounts(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		e, track := drawUnmatchedEvidence(t), drawTrackSeconds(t)
		gap := rapid.Float64Range(0, 600).Draw(t, "gap")
		short, long := e, e
		short.DurationDeltaSeconds, long.DurationDeltaSeconds = secs(-gap), secs(gap)

		if a, b := service.ScoreConfidence(short, track), service.ScoreConfidence(long, track); a != b {
			t.Fatalf("a file %v s short scored %v and one %v s long scored %v, want the same", gap, a, gap, b)
		}
	})
}

func TestScoreConfidence_ATrustedChannelAResolvedCandidateAndNoQualifierNeverLowerTheScore(t *testing.T) {
	better := map[string]func(*domain.AcquisitionEvidence){
		"topic channel": func(e *domain.AcquisitionEvidence) { e.Channel = channelTopic },
		"resolved":      func(e *domain.AcquisitionEvidence) { e.Resolved = true },
		"no qualifier":  func(e *domain.AcquisitionEvidence) { e.Qualifiers = nil },
	}
	for name, improve := range better {
		t.Run(name, func(t *testing.T) {
			rapid.Check(t, func(t *rapid.T) {
				e, track := drawUnmatchedEvidence(t), drawTrackSeconds(t)
				improved := e
				improve(&improved)

				if before, after := service.ScoreConfidence(e, track), service.ScoreConfidence(improved, track); after < before {
					t.Fatalf("%s scored %v, below %v for %+v", name, after, before, e)
				}
			})
		})
	}
}

func storedISRCAndEvidence(t *testing.T, ledger *memory.Ledger, id ids.TrackId) (string, domain.AcquisitionEvidence) {
	t.Helper()
	got, _ := ledger.Track(id)
	stored, err := evidence.NewCodec().Decode(got.Evidence)
	if err != nil {
		t.Fatalf("evidence not stored as JSON: %v (%q)", err, got.Evidence)
	}
	if got.ISRC == nil {
		return "", stored
	}
	return *got.ISRC, stored
}

func TestExecute_WritesBackOnlyAProvenISRCAndStoresWhereItCameFrom(t *testing.T) {
	const resolvedISRC, recording, catalogLength = "USUG11904206", "blinding-lights-single", 200.0
	catalogISRC, pin := "USUG11904999", domain.MBID(recording)
	identity := domain.ResolvedRecording{ISRC: resolvedISRC, MBID: recording, MBIDs: []domain.MBID{recording}}
	doubtedIdentity := identity
	doubtedIdentity.ReferenceDoubted = true
	fingerprinted := func() *identifier {
		return &identifier{match: domain.RecordingMatch{AcoustID: "ac-1", Results: []domain.AcoustIDResult{
			{Score: 0.97, Recordings: []domain.LinkedRecording{{MBID: recording}}},
		}}}
	}
	tests := []struct {
		name        string
		catalogISRC *string
		catalogMBID *domain.MBID
		identity    domain.ResolvedRecording
		identifier  *identifier
		probed      float64
		wantVerdict string
		wantISRC    string
		wantSource  domain.ProofSource
	}{
		{"the catalog's own ISRC is kept over a proven one", &catalogISRC, nil, identity, fingerprinted(), 0, "hard", catalogISRC, domain.ProofCatalog},
		{"the pinned recording's ISRC", nil, &pin, identity, nil, 0, "", resolvedISRC, domain.ProofPinnedRecording},
		{"a fingerprint-proven ISRC", nil, nil, identity, fingerprinted(), 0, "hard", resolvedISRC, domain.ProofFingerprint},
		{"a fingerprint the length demotes to soft proves nothing", nil, nil, identity, fingerprinted(), catalogLength + 10, "soft", "", domain.ProofUnproven},
		{"a fingerprint on a doubted reference is only soft, so it proves nothing", nil, nil, doubtedIdentity, fingerprinted(), 0, "soft", "", domain.ProofUnproven},
		{"an unproven resolver ISRC", nil, nil, identity, nil, 0, "", "", domain.ProofUnproven},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track := pendingBlindingLights()
			track.ISRC, track.CatalogMBID, track.CatalogDuration = tt.catalogISRC, tt.catalogMBID, music.KnownTrackLength(catalogLength)
			wiring := noVerification()
			if tt.identifier != nil {
				wiring = verifiedBy(tt.identifier)
			}
			wiring = resolving(&resolver{identity: tt.identity}, wiring)
			stages := noStages()
			if tt.probed > 0 {
				stages = noStages(probedBy(lengthProber(tt.probed)))
			}

			ledger, err := acquireVerified(t, track, freshAudioSource{}, wiring, stages)

			requireReady(t, ledger, track.ID, err)
			isrc, stored := storedISRCAndEvidence(t, ledger, track.ID)
			if stored.Verdict != tt.wantVerdict {
				t.Fatalf("verdict = %q, want %q: the row must reach the path it names", stored.Verdict, tt.wantVerdict)
			}
			if isrc != tt.wantISRC || stored.ISRCSource != tt.wantSource {
				t.Errorf("stored ISRC %q with isrc_source %q, want %q with %q", isrc, stored.ISRCSource, tt.wantISRC, tt.wantSource)
			}
		})
	}
}

func TestExecute_DrinkingInLAWritesNoGuessedISRC(t *testing.T) {
	const (
		drinkingISRC  = "CAA509814003"
		drinkingAlbum = "5d6efd30-23c6-4a9b-85af-706ea2df9022"
		drinkingRemix = "d3dc2825-20c0-4a4f-a963-baa589049146"
	)
	recorded := service.NewRecordedResolver(
		[]music.RecordingIdentity{{Title: "Drinking in L.A.", Artist: "Bran Van 3000", ISRC: drinkingISRC, RecordingMBID: drinkingRemix, DurationSeconds: 236}},
		[]domain.ISRCRecording{{MBID: drinkingAlbum, Duration: music.KnownTrackLength(236)}}, nil)
	track := pendingBlindingLights()
	track.Title, track.Artist, track.Album, track.CatalogDuration = "Drinking in L.A.", "Bran Van 3000", "Glee", music.KnownTrackLength(236)
	source := &offeringSource{found: []domain.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=-_5yNLsZ5Pk",
		downloadtest.WithTitle("Drinking in L.A."),
		downloadtest.WithChannel("Bran Van 3000 - Topic"),
		downloadtest.WithCategories([]string{"Music"}),
	)}}
	var resolved domain.ResolvedRecording
	stages := noStages()
	stages.Observer = func(ac *service.AcquisitionContext) { resolved = ac.Identity }

	ledger, err := acquireVerified(t, track, source, resolving(recorded, noVerification()), stages)

	requireReady(t, ledger, track.ID, err)
	if resolved.ISRC != drinkingISRC {
		t.Fatalf("resolver identity ISRC = %q, want the search hit's guess %q", resolved.ISRC, drinkingISRC)
	}
	if isrc, stored := storedISRCAndEvidence(t, ledger, track.ID); isrc != "" || stored.ISRCSource != domain.ProofUnproven {
		t.Errorf("stored ISRC %q with isrc_source %q, want none with %q: the search hit's ISRC was never proven", isrc, stored.ISRCSource, domain.ProofUnproven)
	}
}
