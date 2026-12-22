package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestRerecording_NoConfidentOriginalTakesTheOfficialRerecordingLabelledAsIt(t *testing.T) {
	cases := []struct {
		name          string
		storedSeconds float64
		run           func(*downloadtest.AcquisitionServices, context.Context, core.AcquisitionJob) error
	}{
		{"replace of the 292 s live file", 292, (*downloadtest.AcquisitionServices).ExecuteReplace},
		{"acquire", 0, (*downloadtest.AcquisitionServices).Execute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			golden := seedItsOnlyLove(t, tc.storedSeconds, nil)
			finder := findsGoldenRerecording()

			if err := tc.run(golden.service(&itsOnlyLoveSources{}, finder), t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
				t.Fatalf("run: %v, want the re-recording committed", err)
			}

			if len(finder.queries) != 1 || finder.queries[0].OriginalMBID != recklessMBID {
				t.Errorf("finder queries = %+v, want one for the Reckless recording", finder.queries)
			}
			requireClassicVersionCommitted(t, golden)
		})
	}
}

func requireClassicVersionCommitted(t *testing.T, golden itsOnlyLoveTrack) {
	t.Helper()
	row := golden.row()
	if row.AudioRef == nil || golden.store.objects[*row.AudioRef] != "audio of "+classicVersionURL {
		t.Fatalf("serving audio = %v, want the classic version's audio", row.AudioRef)
	}
	if len(golden.ledger.completed) != 1 || golden.ledger.completed[0].Relabel == nil || *golden.ledger.completed[0].Relabel != goldenRerecording() {
		t.Fatalf("completions = %+v, want one relabelled as the golden re-recording", golden.ledger.completed)
	}
	if row.Title != goldenRerecording().Title || row.CatalogMBID == nil || *row.CatalogMBID != goldenRerecording().MBID {
		t.Errorf("track = %q %v, want it labelled as the classic version", row.Title, row.CatalogMBID)
	}
}

func TestRerecording_AFoundOriginalNeverAsksForARerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	finder := findsGoldenRerecording()

	if err := golden.service(&itsOnlyLoveSources{originalOnTopic: true}, finder).Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none once the original is found", finder.queries)
	}
	if len(golden.ledger.completed) != 1 || golden.ledger.completed[0].Relabel != nil {
		t.Fatalf("completions = %+v, want one with no relabel", golden.ledger.completed)
	}
	if row := golden.row(); row.AudioRef == nil || golden.store.objects[*row.AudioRef] != "audio of "+recklessTopicURL {
		t.Errorf("serving audio = %v, want the Reckless recording", row.AudioRef)
	}
}

func TestRerecording_AFailedRerecordingTierKeepsTheOriginalFailure(t *testing.T) {
	cases := []struct {
		name      string
		sources   *itsOnlyLoveSources
		finder    *stubRerecordingFinder
		wantCode  music.FailureCode
		wantAsked int
	}{
		{"the finder errors", &itsOnlyLoveSources{}, &stubRerecordingFinder{err: errors.New("musicbrainz 503")}, music.FailureNoConfidentMatch, 1},
		{"the finder finds nothing", &itsOnlyLoveSources{}, &stubRerecordingFinder{}, music.FailureNoConfidentMatch, 1},
		{"the re-recording pass fails too", &itsOnlyLoveSources{rerecordingBroken: true}, findsGoldenRerecording(), music.FailureNoConfidentMatch, 1},
		{"the original is found but its download fails", &itsOnlyLoveSources{originalOnTopic: true, originalFetchFails: true}, findsGoldenRerecording(), music.FailureDownloadFailed, 0},
		{"a source outage", &itsOnlyLoveSources{originalOutage: true}, findsGoldenRerecording(), music.FailureSourceUnavailable, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			golden := seedItsOnlyLove(t, 0, nil)

			err := golden.service(tc.sources, tc.finder).Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

			if got := failureCodeOf(err); got != tc.wantCode {
				t.Errorf("failure code = %q (%v), want %q", got, err, tc.wantCode)
			}
			if len(tc.finder.queries) != tc.wantAsked {
				t.Errorf("finder asked %d times, want %d", len(tc.finder.queries), tc.wantAsked)
			}
			if len(golden.ledger.completed) != 0 {
				t.Errorf("completions = %+v, want none", golden.ledger.completed)
			}
			if tc.wantAsked == 0 && searchedForTheRerecording(tc.sources) {
				t.Errorf("searched %q after an outage, want no re-recording pass", goldenRerecording().Title)
			}
		})
	}
}

func searchedForTheRerecording(sources *itsOnlyLoveSources) bool {
	return slices.ContainsFunc(sources.requests, func(req core.FindRequest) bool {
		return req.Title == goldenRerecording().Title
	})
}

func TestRerecording_AReplaceOfAFittingOriginalTakesNoRerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 195, nil)
	finder := findsGoldenRerecording()

	err := golden.service(&itsOnlyLoveSources{}, finder).ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
		t.Errorf("failure code = %q (%v), want no_confident_match", got, err)
	}
	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none for a stored file that fits the catalog length", finder.queries)
	}
	if row := golden.row(); row.AudioRef == nil || *row.AudioRef != golden.ref || row.Title != "It's Only Love" {
		t.Errorf("track = %q on %v, want the original kept on %q", row.Title, row.AudioRef, golden.ref)
	}
}

func TestRerecording_AReplaceOfAFileWhoseLengthIsUnknownTakesNoRerecording(t *testing.T) {
	cases := []struct {
		name   string
		forget func(row *ledgerTrack)
	}{
		{"no catalog length beside a stored file far off the old one", func(row *ledgerTrack) {
			row.CatalogDuration, row.StoredDuration = music.TrackLength{}, music.KnownTrackLength(292)
		}},
		{"no stored length beside the catalog length", func(row *ledgerTrack) { row.StoredDuration = music.TrackLength{} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			golden := seedItsOnlyLove(t, 195, nil)
			row := golden.row()
			tc.forget(&row)
			golden.book.Seed(row)
			finder := findsGoldenRerecording()

			err := golden.service(&itsOnlyLoveSources{}, finder).ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

			if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
				t.Errorf("failure code = %q (%v), want no_confident_match from the search, not an earlier failure", got, err)
			}
			if len(finder.queries) != 0 {
				t.Errorf("finder queries = %+v, want none: an unknown length never shows the stored file is wrong", finder.queries)
			}
		})
	}
}

func TestRerecording_AGatedUpgradeNeverTakesARerecording(t *testing.T) {
	for _, storedSeconds := range []float64{195, 292} {
		golden := seedItsOnlyLove(t, storedSeconds, nil)
		finder := findsGoldenRerecording()
		sources := &itsOnlyLoveSources{}
		track, err := golden.ledger.Get(t.Context(), golden.trackId, golden.userId)
		if err != nil || track == nil {
			t.Fatalf("load track: %v %v", track, err)
		}

		_, err = golden.service(sources, finder).ReplaceGated(t.Context(), core.AcquisitionJob{UserID: golden.userId}, track, matching.ReplacementGate{Current: core.GradeD, CatalogLength: music.KnownTrackLength(195), StoredLength: music.KnownTrackLength(storedSeconds)})

		if err == nil {
			t.Errorf("stored %v s: ReplaceGated succeeded, want the stored file kept", storedSeconds)
		}
		if len(finder.queries) != 0 || len(sources.requests) != 1 {
			t.Errorf("stored %v s: finder asked %d times, searched %d times, want no re-recording pass", storedSeconds, len(finder.queries), len(sources.requests))
		}
		if row := golden.row(); row.AudioRef == nil || *row.AudioRef != golden.ref {
			t.Errorf("stored %v s: audio_ref = %v, want the stored %q kept", storedSeconds, row.AudioRef, golden.ref)
		}
	}
}

func TestRerecording_TheSecondSearchCarriesNoPinOrKnownURLOfTheOriginal(t *testing.T) {
	pins := []core.CatalogSource{
		{Provider: "soundcloud", ExternalID: "reckless", URL: "https://soundcloud.com/bryanadams/its-only-love"},
		{Provider: string(youtube.Provider), ExternalID: "recklessIOL"},
	}
	golden := seedItsOnlyLove(t, 0, pins)
	sources := &itsOnlyLoveSources{}
	if err := acquireFromAKnownSourceURL(t.Context(), golden, sources); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	var rerecordingSearches int
	for _, req := range sources.requests {
		if req.Title != goldenRerecording().Title {
			requireCarriesThePinsAndKnownURL(t, req)
			continue
		}
		rerecordingSearches++
		if len(req.CatalogSources) != 0 || req.KnownSourceURL != "" {
			t.Errorf("re-recording request carries pins %+v / known URL %q, want none of the original's", req.CatalogSources, req.KnownSourceURL)
		}
	}
	if rerecordingSearches == 0 {
		t.Fatalf("requests = %+v, want a search for the re-recording", sources.requests)
	}
}

func requireCarriesThePinsAndKnownURL(t *testing.T, req core.FindRequest) {
	t.Helper()
	if len(req.CatalogSources) != 2 || req.KnownSourceURL == "" {
		t.Errorf("original request = %+v, want it to carry the original's pins and known URL", req)
	}
}

func acquireFromAKnownSourceURL(ctx context.Context, golden itsOnlyLoveTrack, sources *itsOnlyLoveSources) error {
	row := golden.row()
	useSource(&row, "https://soundcloud.com/bryanadams/its-only-love")
	golden.book.Seed(row)
	return errtest.Surface(golden.service(sources, findsGoldenRerecording()).Execute(ctx, core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}))
}

func TestRerecording_AReplaceOfAGradeFFileTakesTheRerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 195, nil)
	row := golden.row()
	row.Evidence = core.StoredEvidence{Acquisition: core.AcquisitionEvidence{Grade: core.GradeF}}
	golden.book.Seed(row)

	if err := golden.service(&itsOnlyLoveSources{}, findsGoldenRerecording()).ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v, want the grade F file replaced by the re-recording", err)
	}

	if len(golden.ledger.completed) != 1 || golden.ledger.completed[0].Relabel == nil {
		t.Fatalf("completions = %+v, want one relabelled as the re-recording", golden.ledger.completed)
	}
}

func TestRerecording_EachPassRemembersItsRejectionsOnItsOwnBasis(t *testing.T) {
	for _, sources := range []*itsOnlyLoveSources{{}, {rerecordingBroken: true}} {
		golden := seedItsOnlyLove(t, 0, nil)
		rejections := memory.NewRejectionRepo(downloadtest.FixedNow, golden.trackId)
		svc := golden.service(sources, findsGoldenRerecording(), withServiceRejections(rejections))

		_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		var drm []core.CandidateRejectionRecord
		for _, rec := range rejections.Recorded() {
			if rec.SourceKey == sourcekey.Of(recklessDRMURL) {
				drm = append(drm, rec)
			}
		}
		want := core.RejectionBasis{ExpectedSeconds: 195, ReferenceMBID: recklessMBID}
		if len(drm) != 1 || drm[0].Basis != want {
			t.Errorf("re-recording broken %v: DRM copy records = %+v, want one judged on the original's basis %+v", sources.rerecordingBroken, drm, want)
		}
	}
}

func TestRerecording_AFailedSecondPassLeavesTheOriginalsRecordsAsIfNoSecondPassRan(t *testing.T) {
	recordedWith := func(finder *stubRerecordingFinder) []core.CandidateRejectionRecord {
		golden := seedItsOnlyLove(t, 0, nil)
		rejections := memory.NewRejectionRepo(downloadtest.FixedNow, golden.trackId)
		svc := golden.service(&itsOnlyLoveSources{rerecordingBroken: true}, finder, withServiceRejections(rejections))

		_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		records := rejections.Recorded()
		for i := range records {
			records[i].TrackID = ids.TrackId{}
		}
		return records
	}

	withSecondPass, withoutSecondPass := recordedWith(findsGoldenRerecording()), recordedWith(&stubRerecordingFinder{})

	if len(withoutSecondPass) == 0 {
		t.Fatal("the original pass recorded no rejection, so the comparison proves nothing")
	}
	if !reflect.DeepEqual(withSecondPass, withoutSecondPass) {
		t.Errorf("records after a failed second pass = %+v, want exactly the original's %+v", withSecondPass, withoutSecondPass)
	}
}

type probeOriginalOutageSource struct{ requests []core.FindRequest }

func (*probeOriginalOutageSource) Name() core.SourceName { return "probe-outage" }

func (s *probeOriginalOutageSource) Find(_ context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.requests = append(s.requests, req)
	if req.Title == goldenRerecording().Title {
		return nil, nil
	}
	return nil, &core.SourceUnavailableError{Source: "probe-outage", Err: errors.New("http error 503")}
}

func (*probeOriginalOutageSource) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, errors.New("never fetched")
}

func TestRerecording_AnOutageOnOneSourceWithNoMatchOnTheOthersTakesNoRerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	finder := findsGoldenRerecording()
	outage := &probeOriginalOutageSource{}
	others := &itsOnlyLoveSources{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(outage, others), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(finder))

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none after a source outage", finder.queries)
	}
	for _, req := range others.requests {
		if req.Title == goldenRerecording().Title {
			t.Errorf("searched %q after an outage, want no re-recording pass", req.Title)
		}
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

func TestRerecording_AReplaceWhoseRerecordingDownloadFailsLeavesTheTrackAsItWas(t *testing.T) {
	golden := seedItsOnlyLove(t, 292, nil)
	sources := &itsOnlyLoveSources{rerecordingBroken: true}
	finder := findsGoldenRerecording()
	svc := golden.service(sources, finder)

	for run := 1; run <= 2; run++ {
		err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
			t.Errorf("run %d: failure code = %q (%v), want no_confident_match", run, got, err)
		}
		golden.requireKept(t, finder, run)
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

type failingPinDownloads struct{}

func (failingPinDownloads) MarkUnplayable(context.Context, []core.AudioCandidate) {}

func (failingPinDownloads) Download(context.Context, string, string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, errors.New("fetch: http error 403")
}

func TestRerecording_AnOriginalWhoseSoundCloudPinFailsToDownloadNeverAsksForARerecording(t *testing.T) {
	pins := []core.CatalogSource{{Provider: "soundcloud", ExternalID: "1", URL: "https://soundcloud.com/bryanadams/its-only-love-reckless"}}
	golden := seedItsOnlyLove(t, 0, pins)
	sources := &itsOnlyLoveSources{}
	finder := findsGoldenRerecording()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(savedlink.MustNewSource(failingPinDownloads{}, savedlink.NoPageReader()), sources), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(finder))

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if got := failureCodeOf(err); got != music.FailureDownloadFailed {
		t.Errorf("failure code = %q (%v), want the original's download_failed kept", got, err)
	}
	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none: a source has the original", finder.queries)
	}
	if row := golden.row(); row.AudioRef != nil {
		t.Errorf("audio ref = %v, want none stored", row.AudioRef)
	}
}

func TestRerecording_ALabelNamingTheTrackItselfRunsNoSecondPass(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	row := golden.row()
	same := goldenRerecording().MBID
	row.CatalogMBID = &same
	golden.book.Seed(row)
	sources := &itsOnlyLoveSources{}

	err := golden.service(sources, findsGoldenRerecording()).Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
		t.Errorf("failure code = %q (%v), want no_confident_match", got, err)
	}
	for _, req := range sources.requests {
		if req.Title == goldenRerecording().Title {
			t.Errorf("searched %q for a track already on that recording, want no second pass", req.Title)
		}
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

type probeCancellingSource struct {
	*itsOnlyLoveSources
	cancel context.CancelFunc
}

func (s probeCancellingSource) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.requests = append(s.requests, req)
	s.cancel()
	return nil, nil
}

func TestRerecording_AJobCancelledDuringTheFirstPassNeverAsksForARerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	finder := findsGoldenRerecording()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	sources := probeCancellingSource{&itsOnlyLoveSources{}, cancel}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(sources), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(finder))

	_ = svc.Execute(ctx, core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none once the job is cancelled", finder.queries)
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

func TestRerecording_TheRerecordingIsTaggedAndStoredUnderItsOwnLabels(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	var tags core.TrackTags
	svc := golden.service(&itsOnlyLoveSources{}, findsGoldenRerecording(), withServiceTagger(&capturingTagger{tags: &tags}))

	if err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if tags.Title != "It’s Only Love (classic version)" || tags.Album != "It’s Only Love" || tags.Year != 2025 || tags.ISRC != "IETLH2500023" {
		t.Errorf("tags = %+v, want the classic version's title, album, year and ISRC", tags)
	}
	row := golden.row()
	if row.Album != "It’s Only Love" || row.Year == nil || *row.Year != 2025 || row.ISRC == nil || *row.ISRC != "IETLH2500023" {
		t.Errorf("track album %q year %v ISRC %v, want the classic version's", row.Album, row.Year, row.ISRC)
	}
}

type probeBlockingRerecordingSource struct{ *itsOnlyLoveSources }

func (s probeBlockingRerecordingSource) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	if req.Title == goldenRerecording().Title {
		s.requests = append(s.requests, req)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return s.itsOnlyLoveSources.Find(ctx, req)
}

func TestRerecording_ASecondPassThatRunsOutOfTimeFailsAsATimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		golden := seedItsOnlyLove(t, 292, nil)
		sources := probeBlockingRerecordingSource{&itsOnlyLoveSources{}}
		svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(sources), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(findsGoldenRerecording()))
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		err := svc.ExecuteReplace(ctx, core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		reached := false
		for _, req := range sources.requests {
			reached = reached || req.Title == goldenRerecording().Title
		}
		if !reached {
			t.Fatalf("requests = %+v, want the deadline to land in the re-recording pass", sources.requests)
		}
		if got := failureCodeOf(err); got != music.FailureAcquisitionCancelled && got != music.FailureSourceUnavailable {
			t.Errorf("failure code = %q (%v), want a timeout, not the original's no_confident_match", got, err)
		}
		if row := golden.row(); row.AudioRef == nil || *row.AudioRef != golden.ref || row.Title != "It's Only Love" {
			t.Errorf("track = %q on %v, want the stored file and labels kept", row.Title, row.AudioRef)
		}
	})
}

type capturingTagger struct{ tags *core.TrackTags }

func (r *capturingTagger) Tag(_ context.Context, _ string, tags core.TrackTags) error {
	*r.tags = tags
	return nil
}

func withServiceTagger(t ports.AudioTagger) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Tagger = t }
}
