package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/music"
	"errors"
	"reflect"
	"testing"
)

func TestResolveIdentity_NeverWritesTheMBLengthIntoTheTrack(t *testing.T) {
	tests := []struct {
		name     string
		identity core.ResolvedRecording
		want     float64
	}{
		{"a trusted MB length is the expected length", core.ResolvedRecording{Duration: music.KnownTrackLength(181), ISRC: "USUM71922973"}, 181},
		{"a doubted MB length is never the expected length", core.ResolvedRecording{Duration: music.KnownTrackLength(181), ISRC: "USUM71922973", ReferenceDoubted: true}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := &stubResolver{identity: tt.identity}
			ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Smaxk Or Die", Artist: "Fatt Smaxk"}}

			pipeline.ResolveIdentity(t.Context(), resolver, ac)

			if ac.Track.CatalogDuration.Known() {
				t.Errorf("track duration = %v, want the MB length kept off the track", ac.Track.CatalogDuration.Seconds())
			}
			if ac.ExpectedLength() != music.KnownTrackLength(tt.want) {
				t.Errorf("ExpectedLength() = %v, want %v", ac.ExpectedLength().Seconds(), tt.want)
			}
			if ac.Track.ISRC != "" || ac.Identity.ISRC != "USUM71922973" {
				t.Errorf("track isrc %q, identity isrc %q, want the guess on the identity only", ac.Track.ISRC, ac.Identity.ISRC)
			}
		})
	}
}

func TestResolveIdentity_NeverOverwritesSavedDuration(t *testing.T) {
	resolver := &stubResolver{identity: core.ResolvedRecording{Duration: music.KnownTrackLength(999)}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "T", Artist: "A", CatalogDuration: music.KnownTrackLength(200)}}

	pipeline.ResolveIdentity(t.Context(), resolver, ac)

	if ac.Track.CatalogDuration != music.KnownTrackLength(200) {
		t.Errorf("duration = %v, want the saved 200 kept", ac.Track.CatalogDuration)
	}
}

func TestResolveIdentity_ResolverErrorIsNonFatal(t *testing.T) {
	resolver := &stubResolver{err: errors.New("discovery down")}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "T", Artist: "A", CatalogDuration: music.KnownTrackLength(200)}}

	pipeline.ResolveIdentity(t.Context(), resolver, ac)

	if ac.Track.CatalogDuration != music.KnownTrackLength(200) || !ac.Identity.IsZero() {
		t.Errorf("a resolver failure must leave the track untouched, got %+v", ac.Track)
	}
}

func TestResolveIdentity_QueryCarriesEveryFactTheLibraryKnowsOfTheTrack(t *testing.T) {
	explicit := true
	stub := &stubResolver{}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{
		Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "USUM71915000",
		Year: 2019, TrackNumber: 3, CatalogDuration: music.KnownTrackLength(215), CatalogExplicit: &explicit, CatalogMBID: "mbid-1",
		CatalogSources: []core.CatalogSource{{Provider: "deezer", ExternalID: "42", URL: "https://deezer.example/42"}},
	}}

	pipeline.ResolveIdentity(t.Context(), stub, ac)

	want := music.RecordingIdentity{
		Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "USUM71915000",
		Year: 2019, Position: music.TrackPosition{Track: 3}, DurationSeconds: 215, Explicit: &explicit, RecordingMBID: "mbid-1",
		Sources: []music.ProviderRef{{Provider: "deezer", ExternalID: "42", URL: "https://deezer.example/42"}},
	}
	if len(stub.queries) != 1 || !reflect.DeepEqual(stub.queries[0], want) {
		t.Errorf("queries = %+v, want one carrying %+v", stub.queries, want)
	}
}

func lengthsOf(ac *pipeline.AcquisitionContext) matching.LengthPolicy {
	if ac.Identity.ReferenceDoubted {
		return matching.DoubtedLengthPolicy(ac.Track.CatalogDuration)
	}
	return matching.NewLengthPolicy(ac.Track.CatalogDuration, ac.Identity.Duration)
}

func provenISRCOf(ac *pipeline.AcquisitionContext) (core.ISRC, core.ProofSource) {
	return matching.ProveISRC(matching.ProofFacts{
		CatalogISRC: ac.Track.ISRC,
		CatalogMBID: ac.Track.CatalogMBID,
		Identity:    ac.Identity,
		HardVerdict: ac.Verdict.Kind == matching.VerdictHard,
		Surviving:   ac.Verdict.Surviving,
	})
}

func TestResolvedIdentity_StandingInTheDarkCatalogLengthConflictReachesTheReaders(t *testing.T) {
	const isrc, mbid = "USAAA2400001", "standing-in-the-dark-live"
	resolver := downloadtest.RecordedResolver(
		[]music.RecordingIdentity{{Title: "Standing In The Dark (Live)", Artist: "Artist", ISRC: isrc, RecordingMBID: mbid, DurationSeconds: 197}},
		[]core.ISRCRecording{{MBID: mbid, Duration: music.KnownTrackLength(197)}}, nil)
	ac := &pipeline.AcquisitionContext{
		Track:   pipeline.TrackRef{Title: "Standing In The Dark (Live)", Artist: "Artist", ISRC: isrc, CatalogDuration: music.KnownTrackLength(300)},
		Verdict: matching.AudioVerdict{Kind: matching.VerdictHard, Surviving: []core.LinkedRecording{{MBID: mbid}}},
	}

	pipeline.ResolveIdentity(t.Context(), resolver, ac)

	if ac.Identity.ReferenceDoubted || ac.Identity.Duration != music.KnownTrackLength(197) {
		t.Fatalf("identity = %+v, want the 197s reference undoubted", ac.Identity)
	}
	if got := lengthsOf(ac).Resolved(); got != music.KnownTrackLength(197) {
		t.Errorf("resolved length = %v, want 197", got)
	}
	if lengthsOf(ac).Corroborated() {
		t.Error("lengths corroborated = true, want false: catalog 300s and reference 197s still disagree")
	}
	ac.Track.ISRC = ""
	if got, source := provenISRCOf(ac); got != isrc || source != core.ProofFingerprint {
		t.Errorf("proven ISRC = (%q, %q), want (%q, fingerprint): with the catalog's own ISRC set aside, the surviving recording on the undoubted reference proves it", got, source, isrc)
	}
}

func TestResolvedRecording_SourceForFindsTheNamedProviderOrSaysItIsMissing(t *testing.T) {
	id := core.ResolvedRecording{Sources: []core.ProviderRef{
		{Provider: "deezer", ExternalID: "123"},
		{Provider: "youtube", ExternalID: "abc"},
	}}

	if got, ok := id.SourceFor("youtube"); !ok || got.ExternalID != "abc" {
		t.Errorf("SourceFor(youtube) = %+v %v", got, ok)
	}
	if _, ok := id.SourceFor("tidal"); ok {
		t.Error("SourceFor(tidal) should report missing")
	}
}
