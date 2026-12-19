package memory_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/previewcheck"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"errors"
	"net/http"
	"testing"
)

func resolverWithNoData(t *testing.T) ports.RecordingResolver {
	t.Helper()
	resolver, err := pipeline.NewIdentityResolver(pipeline.ResolverPorts{
		Search:      downloadtest.SilentRecordingSearch(),
		ISRC:        memory.NoopISRCLookup(),
		Recording:   memory.NoopRecordingLookup(),
		Rerecording: memory.NoopRerecordingLookup(),
	})
	if err != nil {
		t.Fatalf("NewMusicBrainzResolver: %v", err)
	}
	return resolver
}

func TestNoopRecordingResolver_ResolvesASongNobodyKnowsToNothingLikeTheRealResolverWithNoData(t *testing.T) {
	resolvers := map[string]ports.RecordingResolver{
		"no-op":                memory.NoopRecordingResolver(),
		"musicbrainz, no data": resolverWithNoData(t),
	}
	for name, resolver := range resolvers {
		t.Run(name, func(t *testing.T) {
			got, err := resolver.Resolve(t.Context(), music.RecordingIdentity{Title: "Fixture Song", Artist: "Fixture Artist", ISRC: "USAT21234567"})

			if err != nil || got.MBID != "" {
				t.Errorf("Resolve = %+v, %v, want no recording and no error", got, err)
			}
		})
	}
}

func realMatcherWithNoLookupKey() ports.PreviewMatcher {
	printer := previewcheck.NewFpcalcPrinter("fpcalc")
	previews := previewcheck.MustNew(previewcheck.Deps{Client: &http.Client{}, BaseURL: previewcheck.BaseURL, Printer: printer, Sleep: downloadtest.InstantSleep, Now: downloadtest.FixedNow})
	return previewcheck.NewMatcher(previews, printer, previewcheck.DefaultMatchMaxBitErrorRate)
}

func TestNoopPreviewMatcher_AnswersUnavailableLikeTheRealMatcherWithNothingToLookUp(t *testing.T) {
	matchers := map[string]ports.PreviewMatcher{
		"no-op":                       memory.NoopPreviewMatcher(),
		"deezer, no ISRC or track id": realMatcherWithNoLookupKey(),
	}
	for name, matcher := range matchers {
		t.Run(name, func(t *testing.T) {
			got, err := matcher.MatchesPreview(t.Context(), "file.mp3", core.PreviewTarget{})

			if err != nil || got.Matched || got.Unavailable == "" {
				t.Errorf("MatchesPreview = %+v, %v, want unavailable with a reason, unmatched and no error", got, err)
			}
		})
	}
}

func TestNoopAudioIdentifier_SaysNoIdentifierIsWiredSoVerificationIsSkipped(t *testing.T) {
	got, err := memory.NoopAudioIdentifier().Identify(t.Context(), "file.mp3", music.KnownTrackLength(200))

	if !errors.Is(err, core.ErrNoAudioIdentifier) || len(got.MBIDs) != 0 {
		t.Errorf("Identify = %+v, %v, want no match and ErrNoAudioIdentifier", got, err)
	}
}

func TestNoopStoredAudioReader_SaysNoReaderIsWiredSoTheStoredFileIsNotChecked(t *testing.T) {
	path, err := memory.NoopStoredAudioReader().CopyStored(t.Context(), "audio/a.mp3", t.TempDir())

	if !errors.Is(err, core.ErrNoStoredAudioReader) || path != "" {
		t.Errorf("CopyStored = %q, %v, want no path and ErrNoStoredAudioReader", path, err)
	}
}

func TestNoopLookups_FindNothingAndFailNothing(t *testing.T) {
	ctx := t.Context()
	const mbid core.MBID = "0f8e2f0a-8b8b-4c62-9f3f-0d4f6f2d1c11"
	facts, found, err := memory.NoopRecordingLookup().RecordingByMBID(ctx, mbid)
	if err != nil || found || facts.MBID != "" {
		t.Errorf("RecordingByMBID = %+v, %v, %v, want not found and no error", facts, found, err)
	}
	if got, err := memory.NoopISRCLookup().RecordingsByISRC(ctx, "USAT21234567"); err != nil || len(got) != 0 {
		t.Errorf("RecordingsByISRC = %v, %v, want none and no error", got, err)
	}
	works, err := memory.NoopRerecordingLookup().WorkRecordings(ctx, mbid)
	if err != nil || len(works) != 0 {
		t.Errorf("WorkRecordings = %v, %v, want none and no error", works, err)
	}
	if detail, found, err := memory.NoopRerecordingLookup().RecordingDetail(ctx, mbid); err != nil || found || detail.MBID != "" {
		t.Errorf("RecordingDetail = %+v, %v, %v, want not found and no error", detail, found, err)
	}
	if label, found, err := memory.NoopRerecordingFinder().FindRerecording(ctx, core.RerecordingQuery{}); err != nil || found || label.Title != "" {
		t.Errorf("FindRerecording = %+v, %v, %v, want not found and no error", label, found, err)
	}
}

func TestNoopRejectionStore_KeepsNoRejectionItWasGiven(t *testing.T) {
	store, track := memory.NoopRejectionStore(), ids.NewTrackId()
	if err := store.Record(t.Context(), []core.CandidateRejectionRecord{{TrackID: track, SourceKey: "fixture:a", Reason: "duration"}}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	got, err := store.Active(t.Context(), track, downloadtest.FixedNow())

	if err != nil || len(got) != 0 {
		t.Errorf("Active = %v, %v, want none and no error", got, err)
	}
}

func TestNoopAudioTagger_LeavesTheFileAndReportsNoError(t *testing.T) {
	if err := memory.NoopAudioTagger().Tag(t.Context(), "file.mp3", core.TrackTags{Title: "Song"}); err != nil {
		t.Errorf("Tag = %v, want nil", err)
	}
}
