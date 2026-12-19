package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/expiringcache"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"
)

type identityCheck struct {
	fetcher          candidateFetcher
	workspace        ports.ScratchFolder
	identifier       ports.AudioIdentifier
	limiter          *ConcurrencyLimit
	recordingLookup  ports.RecordingLookup
	factsCache       *recordingFactsCache
	now              clock.Func
	timeout          clock.TimeoutFunc
	skips            ports.VerifySkipRecorder
	cuts             matching.Cuts
	candidateTimeout time.Duration
}

type trial struct {
	ac        *AcquisitionContext
	candidate core.AudioCandidate
}

type identification struct {
	verdict          matching.AudioVerdict
	identityVerified bool
}

func (s *identityCheck) previewer(t trial) (ports.PreviewFetcher, bool) {
	if t.ac.Identity.MBID == "" {
		return nil, false
	}
	return s.fetcher.PreviewFetcherFor(t.candidate)
}

func (s *identityCheck) previewIdentification(
	ctx context.Context,
	t trial,
) (*identification, *downloadRejection) {
	previewer, ok := s.previewer(t)
	if !ok {
		return nil, nil
	}

	started := s.now()
	match, err := s.identifyPreview(ctx, t, previewer)
	if err != nil {
		s.noteIdentifyError(ctx, t, err, previewUnidentified)
		return nil, nil
	}

	return s.judgePreview(ctx, t, match, s.now().Sub(started))
}

func (s *identityCheck) judgePreview(
	ctx context.Context,
	t trial,
	match core.RecordingMatch,
	elapsed time.Duration,
) (*identification, *downloadRejection) {
	if t.ac.Replace.isCurrentFile(match) {
		return nil, currentFileRejection(ctx, t)
	}
	verdict := s.classifyMatch(ctx, t, match, t.candidate.Duration.Seconds())
	logPreviewFingerprint(ctx, t, verdict, elapsed)
	judged := verificationResult{verdict: verdict}
	if rejection := judgeVerdict(ctx, t, match, &judged); rejection != nil {
		return nil, rejection
	}
	return &identification{verdict: verdict, identityVerified: judged.identityVerified}, nil
}

type unidentifiedAudio struct {
	event string
	gate  string
}

var (
	previewUnidentified = unidentifiedAudio{event: "acquisition.preview_fallback", gate: core.SkipPreviewFallback}
	fileUnidentified    = unidentifiedAudio{event: "acquisition.identify_failed", gate: core.SkipIdentifyFailed}
)

func (s *identityCheck) noteIdentifyError(
	ctx context.Context,
	t trial,
	err error,
	unidentified unidentifiedAudio,
) {
	if ctx.Err() != nil || errors.Is(err, core.ErrNoAudioIdentifier) {
		return
	}
	slog.WarnContext(ctx, identifyErrorEvent(err, unidentified.event),
		logging.KeyTrackID, t.ac.Track.ID.String(), logging.KeyURL, t.candidate.URL, logging.KeySource, t.candidate.Source,
		logging.KeyError, redact.LogError(err))
	s.recordSkip(unidentified.gate)
}

func identifyErrorEvent(err error, defaultEvent string) string {
	if errors.Is(err, core.ErrIdentifyThrottled) {
		return "acquisition.identify_throttled"
	}
	return defaultEvent
}

func logPreviewFingerprint(
	ctx context.Context,
	t trial,
	verdict matching.AudioVerdict,
	elapsed time.Duration,
) {
	slog.InfoContext(ctx, "acquisition.preview_fingerprint",
		logging.KeyTrackID, t.ac.Track.ID.String(), logging.KeyURL, t.candidate.URL, logging.KeySource, t.candidate.Source,
		"fetch_ms", elapsed.Milliseconds(), "verdict", string(verdict.Kind))
}

func (s *identityCheck) identifyPreview(
	ctx context.Context,
	t trial,
	previewer ports.PreviewFetcher,
) (core.RecordingMatch, error) {
	previewDir, err := s.workspace.Create("preview-*")
	if err != nil {
		return core.RecordingMatch{}, fmt.Errorf("create preview dir: %w", err)
	}
	defer removeScratch(ctx, s.workspace, previewDir)

	previewPath, err := s.fetchPreview(ctx, t, previewer, previewDir)
	if err != nil {
		return core.RecordingMatch{}, err
	}
	identifyCtx, identifyDone := startStage(ctx, t.ac, s.now, "download.identify")
	match, err := s.identifier.Identify(identifyCtx, previewPath, t.candidate.Duration)
	identifyDone(err)
	return match, err
}

func (s *identityCheck) fetchPreview(
	ctx context.Context,
	t trial,
	previewer ports.PreviewFetcher,
	previewDir string,
) (string, error) {
	_, queued := startStage(ctx, t.ac, s.now, "download.queue")
	if err := s.limiter.Acquire(ctx); err != nil {
		queued(err)
		return "", err
	}
	defer s.limiter.Release()
	queued(nil)
	fetchCtx, cancel := s.timeout(ctx, s.candidateTimeout, nil)
	defer cancel()
	fetchCtx, previewDone := startStage(fetchCtx, t.ac, s.now, "download.preview")
	path, err := previewer.FetchPreview(fetchCtx, t.candidate, previewDir, previewSeconds)
	previewDone(err)
	if err != nil {
		return "", candidateTimedOut(ctx, fetchCtx, t.candidate, err)
	}
	return path, nil
}

func (s *identityCheck) identify(
	ctx context.Context,
	t trial,
	filePath string,
	result *verificationResult,
) *downloadRejection {
	if t.ac.Identity.MBID == "" && t.ac.Replace.StoredFingerprintID == "" {
		return nil
	}

	identifyCtx, identifyDone := startStage(ctx, t.ac, s.now, "download.identify")
	match, err := s.identifier.Identify(identifyCtx, filePath, music.TrackLength{})
	identifyDone(err)
	if err != nil {
		s.noteIdentifyError(ctx, t, err, fileUnidentified)
		return nil
	}

	if t.ac.Replace.isCurrentFile(match) {
		return currentFileRejection(ctx, t)
	}
	if t.ac.Identity.MBID == "" {
		return nil
	}
	result.verdict = s.classifyMatch(ctx, t, match, result.probed.Seconds())
	logAudioVerdict(ctx, t, result.verdict, match.Results)
	return judgeVerdict(ctx, t, match, result)
}

type judgedSource struct {
	kind  core.SourceKind
	title string
}

func sourceOf(t trial) judgedSource {
	return judgedSource{kind: matching.SourceKindOf(t.candidate, matching.ChannelClassOf(t.ac.Track.Artist, t.candidate)), title: t.candidate.Title}
}

func (s *identityCheck) classifyMatch(ctx context.Context, t trial, match core.RecordingMatch, probedSeconds float64) matching.AudioVerdict {
	input := judgeInput(t.ac, matching.AudioEvidence{FingerprintHits: match.Results, LengthSeconds: probedSeconds}, sourceOf(t))
	input.Audio.RecordingFacts = versionFactsOf(ctx, s.factsCache, s.recordingLookup, input)
	return matching.AudioVerdictOf(matching.Judge(input, s.cuts), match.Results)
}

func (s *identityCheck) judgeUnfingerprinted(t trial, probedSeconds float64) matching.Verdict {
	return matching.Judge(judgeInput(t.ac, matching.AudioEvidence{LengthSeconds: probedSeconds}, sourceOf(t)), s.cuts)
}

func judgeInput(ac *AcquisitionContext, audio matching.AudioEvidence, source judgedSource) matching.VerdictInput {
	audio.RequireVersionFacts = true
	return matching.VerdictInput{
		Identity:       judgeIdentity(ac),
		Audio:          audio,
		Source:         matching.SourceEvidence{Kind: source.kind},
		CandidateTitle: source.title,
	}
}

func judgeIdentity(ac *AcquisitionContext) matching.IdentityEvidence {
	return matching.IdentityEvidence{
		Version:        identityVersionOf(ac),
		ISRC:           cmp.Or(ac.Track.ISRC, ac.Identity.ISRC),
		MBID:           ac.Identity.MBID,
		MergedMBIDs:    ac.Identity.MBIDs,
		Doubted:        ac.Identity.ReferenceDoubted,
		CatalogSeconds: map[string]float64{"catalog": ac.Track.CatalogDuration.Seconds(), "recording": ac.lengths().Resolved().Seconds()},
		Title:          ac.Track.Title,
		Artist:         ac.Track.Artist,
	}
}

func identityVersionOf(ac *AcquisitionContext) matching.IdentityVersion {
	return matching.IdentityVersion(fmt.Sprintf("mbid=%s;isrc=%s;doubted=%t", ac.Identity.MBID, cmp.Or(ac.Track.ISRC, ac.Identity.ISRC), ac.Identity.ReferenceDoubted))
}

const (
	maxLoggedSurviving     = 5
	maxLoggedResults       = 5
	maxLoggedRecordings    = 5
	maxLoggedReleaseGroups = 5
)

func logAudioVerdict(ctx context.Context, t trial, verdict matching.AudioVerdict, results []core.FingerprintHit) {
	slog.InfoContext(ctx, "acquisition.audio_verdict",
		logging.KeyTrackID, t.ac.Track.ID.String(),
		"candidate_url", t.candidate.URL,
		"verdict", string(verdict.Kind),
		"judged", string(verdict.Judged.Kind),
		"grade", string(verdict.Judged.Grade),
		"reasons", verdict.Judged.Reasons,
		"score", verdict.Score,
		"surviving", loggedSurviving(verdict.Surviving),
		"results", loggedResults(results),
		"reference_doubted", t.ac.Identity.ReferenceDoubted,
	)
}

func loggedSurviving(surviving []core.LinkedRecording) []map[string]any {
	logged := make([]map[string]any, 0, min(len(surviving), maxLoggedSurviving))
	for _, recording := range surviving[:min(len(surviving), maxLoggedSurviving)] {
		logged = append(logged, map[string]any{
			"mbid":                 recording.MBID,
			"title":                recording.Title,
			"release_groups":       loggedReleaseGroups(recording.ReleaseGroups),
			"release_groups_total": len(recording.ReleaseGroups),
		})
	}
	return logged
}

func loggedResults(results []core.FingerprintHit) []map[string]any {
	logged := make([]map[string]any, 0, min(len(results), maxLoggedResults))
	for _, result := range results[:min(len(results), maxLoggedResults)] {
		recordings := make([]string, 0, min(len(result.Recordings), maxLoggedRecordings))
		for _, recording := range result.Recordings[:min(len(result.Recordings), maxLoggedRecordings)] {
			recordings = append(recordings, string(recording.MBID))
		}
		logged = append(logged, map[string]any{"score": result.Score, "recordings": recordings})
	}
	return logged
}

func loggedReleaseGroups(groups []core.ReleaseGroup) []map[string]any {
	logged := make([]map[string]any, 0, min(len(groups), maxLoggedReleaseGroups))
	for _, group := range groups[:min(len(groups), maxLoggedReleaseGroups)] {
		logged = append(logged, map[string]any{"type": group.Type, "secondary_types": group.SecondaryTypes})
	}
	return logged
}

func judgeVerdict(
	ctx context.Context,
	t trial,
	match core.RecordingMatch,
	result *verificationResult,
) *downloadRejection {
	switch result.verdict.Kind {
	case matching.VerdictHard:
		result.identityVerified = true
		return nil
	case matching.VerdictSoft:
		return nil
	case matching.VerdictContradicted:
		return fingerprintRejection(t.candidate, "contradicted: "+strings.Join(result.verdict.Judged.Reasons, "; "))
	case matching.VerdictOtherVersion, matching.VerdictDifferentSong, matching.VerdictUnknown:
		logUnproven(ctx, t, match)
		return nil
	}
	logUnproven(ctx, t, match)
	return nil
}

func logUnproven(
	ctx context.Context,
	t trial,
	match core.RecordingMatch,
) {
	if !match.Known() {
		slog.InfoContext(ctx, "acquisition.identify_unknown",
			logging.KeyTrackID, t.ac.Track.ID.String(), logging.KeyURL, t.candidate.URL, logging.KeySource, t.candidate.Source)
		return
	}
	slog.InfoContext(ctx, "acquisition.identify_uncorroborated",
		logging.KeyTrackID, t.ac.Track.ID.String(), logging.KeyURL, t.candidate.URL, logging.KeySource, t.candidate.Source,
		"want_mbid", t.ac.Identity.MBID, "got_mbids", match.MBIDs)
}

func fingerprintRejection(candidate core.AudioCandidate, reason string) *downloadRejection {
	return &downloadRejection{
		stage:  RejectFingerprint,
		reason: reason,
		err:    fmt.Errorf("candidate %q rejected by fingerprint: %s", candidate.URL, reason),
	}
}

func currentFileRejection(ctx context.Context, t trial) *downloadRejection {
	slog.InfoContext(ctx, "acquisition.candidate_is_current_file",
		logging.KeyTrackID, t.ac.Track.ID.String(), logging.KeyURL, t.candidate.URL, logging.KeySource, t.candidate.Source,
		"stored_acoustid", t.ac.Replace.StoredFingerprintID)
	return &downloadRejection{
		stage:  RejectCurrentFile,
		reason: "current file",
		err:    fmt.Errorf("candidate %q is the file the track already has", t.candidate.URL),
	}
}

const maxVersionLookupsPerCandidate = 3

const (
	recordingFactsTTL = 10 * time.Minute
	recordingFactsCap = 256

	recordingLookupBudget = 30 * time.Second
)

type recordedFacts struct {
	facts core.RecordingFacts
	found bool
}

type recordingFactsCache struct {
	memo    *expiringcache.Memo[core.MBID, recordedFacts]
	flight  singleflight.Group
	timeout clock.TimeoutFunc
}

func newRecordingFactsCache(now clock.Func, timeout clock.TimeoutFunc) *recordingFactsCache {
	return &recordingFactsCache{memo: expiringcache.New[core.MBID, recordedFacts]("recording-facts", recordingFactsTTL, recordingFactsCap, now), timeout: timeout}
}

type recordingFetch func(ctx context.Context, mbid core.MBID) (core.RecordingFacts, bool, error)

func (c *recordingFactsCache) lookup(ctx context.Context, mbid core.MBID, fetch recordingFetch) (core.RecordingFacts, bool, error) {
	if known, ok := c.memo.Get(mbid); ok {
		return known.facts, known.found, nil
	}
	pending := c.flight.DoChan(string(mbid), func() (any, error) {
		if known, ok := c.memo.Peek(mbid); ok {
			return known, nil
		}
		flightCtx, cancel := background.DetachWith(ctx, c.timeout, recordingLookupBudget)
		defer cancel()
		known, err := fetchRecorded(flightCtx, mbid, fetch)
		if err != nil {
			return nil, err
		}
		c.memo.Put(mbid, known)
		return known, nil
	})
	select {
	case <-ctx.Done():
		return core.RecordingFacts{}, false, ctx.Err()
	case result := <-pending:
		if result.Err != nil {
			return core.RecordingFacts{}, false, result.Err
		}
		known := result.Val.(recordedFacts)
		return known.facts, known.found, nil
	}
}

func fetchRecorded(ctx context.Context, mbid core.MBID, fetch recordingFetch) (known recordedFacts, err error) {
	panicked := background.SafeRun(ctx, "acquisition.recording_lookup_panicked", func() {
		var facts core.RecordingFacts
		var found bool
		facts, found, err = fetch(ctx, mbid)
		known = recordedFacts{facts: facts, found: found}
	}, "mbid", mbid)
	if panicked != nil {
		return recordedFacts{}, fmt.Errorf("recording lookup panicked: %w", panicked)
	}
	return known, err
}

func versionFactsOf(ctx context.Context, cache *recordingFactsCache, lookup ports.RecordingLookup, input matching.VerdictInput) map[core.MBID]core.RecordingFacts {
	facts := make(map[core.MBID]core.RecordingFacts)
	candidates := matching.VersionLookupCandidates(input)
	for _, mbid := range candidates[:min(len(candidates), maxVersionLookupsPerCandidate)] {
		if recording, found := cachedRecordingFacts(ctx, cache, lookup, mbid); found {
			facts[mbid] = recording
		}
	}
	if len(candidates) > 0 {
		hits, misses := cache.memo.Stats()
		slog.InfoContext(ctx, "acquisition.recording_facts_memo", "hits", hits, "misses", misses)
	}
	return facts
}

func cachedRecordingFacts(ctx context.Context, cache *recordingFactsCache, lookup ports.RecordingLookup, mbid core.MBID) (core.RecordingFacts, bool) {
	facts, found, err := cache.lookup(ctx, mbid, lookup.RecordingByMBID)
	if err != nil {
		slog.WarnContext(ctx, "acquisition.version_lookup_failed", "mbid", mbid, logging.KeyError, redact.LogError(err))
		return core.RecordingFacts{}, false
	}
	return facts, found
}

func (s *identityCheck) recordSkip(gate string) {
	s.skips.RecordVerifySkip(gate)
}
