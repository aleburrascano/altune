package pipeline

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/matching"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/telemetry"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

type AcquisitionContext struct {
	Job               domain.AcquisitionJob
	Track             TrackRef
	Identity          domain.ResolvedRecording
	Candidates        []domain.AudioCandidate
	SearchUnavailable error
	Ranked            []domain.AudioCandidate
	Selected          *domain.AudioCandidate
	TempPath          string
	TempDir           string
	AudioRef          string
	ProbedDuration    music.TrackLength
	DurationVerified  bool
	IdentityVerified  bool
	Verdict           matching.AudioVerdict
	Confidence        float64
	Evidence          domain.AcquisitionEvidence
	BestEffort        bool
	SourceFormat      domain.SourceFormat

	Rejections []RejectionEntry
	Attempted  []AttemptedCandidate

	Replace ReplaceState

	Pass SearchPass

	PriorRejections []domain.PriorRejection

	Relabel *domain.TrackLabel

	Kind      domain.JobKind
	StartedAt time.Time
	Upgrade   *UpgradeFacts

	rollbackHandedOver bool
}

func cloned[T any](p *T) *T {
	if p == nil {
		return nil
	}
	value := *p
	return &value
}

type AttemptedCandidate struct {
	URL    string
	Window int
}

type ReplaceState struct {
	ExcludeKeys    []string
	PreservedRef   string
	StoredAcoustID domain.AcoustID
	Gate           matching.ReplacementGate

	StoredKnownWrong bool
}

type TrackRef struct {
	ID          ids.TrackId
	UserID      ids.UserId
	Title       string
	Artist      string
	Album       string
	ISRC        string
	Year        int
	TrackNumber int
	AlbumArtist string
	Genre       string

	CatalogDuration music.TrackLength
	CatalogExplicit *bool
	CatalogMBID     domain.MBID
	CatalogSources  []domain.CatalogSource

	AudioSourceURL string
}

func (ac *AcquisitionContext) buildEvidence(candidate domain.AudioCandidate, verified verificationResult) domain.AcquisitionEvidence {
	_, qualifiers := matching.UnrequestedQualifiers(ac.Track.Title, ac.Track.Artist, candidate.Title)
	var delta *float64
	if d, known := ac.durationDelta(candidate, verified.probed); known {
		delta = &d
	}
	return domain.AcquisitionEvidence{
		Verdict:              string(verified.verdict.Kind),
		AcoustIDScore:        verified.verdict.Score,
		DurationDeltaSeconds: delta,
		Channel:              matching.UploaderOf(ac.Track.Artist, candidate),
		Qualifiers:           qualifiers,
		Resolved:             candidate.IsResolved(),
		SourceTitle:          candidate.Title,
	}
}

func (ac *AcquisitionContext) durationDelta(candidate domain.AudioCandidate, probed music.TrackLength) (float64, bool) {
	expected := ac.ExpectedLength()
	if !probed.Known() || !expected.Known() {
		return 0, false
	}
	return probed.Seconds() - expected.Seconds(), true
}

func (ac *AcquisitionContext) adopt(ctx context.Context, evidence domain.AcquisitionEvidence, confidence float64) {
	ac.Evidence = evidence
	ac.Confidence = confidence
	slog.InfoContext(ctx, "acquisition.confidence",
		logging.KeyTrackID, ac.Track.ID.String(),
		"confidence", ac.Confidence,
		"evidence", evidence,
	)
}

func (ac *AcquisitionContext) CollectEvidence() domain.AcquisitionEvidence {
	evidence := ac.Evidence
	_, evidence.ISRCSource = ac.provenISRC()
	if ac.Selected != nil {
		evidence.SourceKind = matching.SourceKindOf(*ac.Selected, evidence.Channel)
	}
	evidence.PipelineGeneration = domain.PipelineGeneration
	evidence.SourceFormatID = ac.SourceFormat.ID
	evidence.SourceKbps = ac.SourceFormat.Kbps
	evidence.Grade = ac.gradeFor(evidence.SourceKind)
	return evidence
}

func (ac *AcquisitionContext) gradeFor(kind domain.SourceKind) domain.Grade {
	if ac.Verdict.Judged.Grade != "" {
		return ac.Verdict.Judged.Grade
	}
	return domain.GradeOf(matching.FingerprintOf(ac.Verdict.Kind), ac.Provenance(), kind)
}

func (ac *AcquisitionContext) provenISRC() (string, domain.ProofSource) {
	return matching.ProveISRC(matching.ProofFacts{
		CatalogISRC: ac.Track.ISRC,
		CatalogMBID: ac.Track.CatalogMBID,
		Identity:    ac.Identity,
		HardVerdict: ac.Verdict.Kind == matching.VerdictHard,
		Surviving:   ac.Verdict.Surviving,
	})
}

func (ac *AcquisitionContext) lengths() matching.LengthPolicy {
	if ac.Identity.ReferenceDoubted {
		return matching.DoubtedLengthPolicy(ac.Track.CatalogDuration)
	}
	return matching.NewLengthPolicy(ac.Track.CatalogDuration, ac.Identity.Duration)
}

func (ac *AcquisitionContext) ExpectedLength() music.TrackLength {
	return ac.lengths().Expected()
}

func (ac *AcquisitionContext) Snapshot() AcquisitionContext {
	copied := *ac
	copied.Track.CatalogSources = slices.Clone(ac.Track.CatalogSources)
	copied.Identity.Sources = slices.Clone(ac.Identity.Sources)
	copied.Identity.MBIDs = slices.Clone(ac.Identity.MBIDs)
	copied.Candidates = slices.Clone(ac.Candidates)
	copied.Ranked = slices.Clone(ac.Ranked)
	copied.Selected = cloned(ac.Selected)
	copied.Evidence.Qualifiers = slices.Clone(ac.Evidence.Qualifiers)
	copied.Evidence.DurationDeltaSeconds = cloned(ac.Evidence.DurationDeltaSeconds)
	copied.Rejections = slices.Clone(ac.Rejections)
	copied.Attempted = slices.Clone(ac.Attempted)
	copied.Replace.ExcludeKeys = slices.Clone(ac.Replace.ExcludeKeys)
	copied.PriorRejections = slices.Clone(ac.PriorRejections)
	copied.Relabel = cloned(ac.Relabel)
	return copied
}

func (ac *AcquisitionContext) clearCandidates() {
	ac.Candidates, ac.Ranked, ac.Selected = nil, nil, nil
}

func (ac *AcquisitionContext) retargetTo(label domain.TrackLabel) {
	ac.clearCandidates()
	ac.Pass = PassAllTiers
	ac.Identity = domain.ResolvedRecording{}
	ac.Track.Title, ac.Track.Album, ac.Track.Year = label.Title, label.Album, label.Year
	ac.Track.ISRC, ac.Track.CatalogMBID, ac.Track.CatalogDuration = label.ISRC, label.MBID, label.Duration
	ac.Track.CatalogSources, ac.Track.AudioSourceURL = nil, ""
	ac.Relabel = &label
}

func (ac *AcquisitionContext) refetchesCurrentSource() bool {
	return ac.Replace.Gate.RefetchesCurrentSource()
}

func (ac *AcquisitionContext) preserveCurrentAudio(track *domain.TrackSnapshot) {
	ac.Replace.PreservedRef = deref(track.AudioRef)
	ac.Track.AudioSourceURL = ""
	if !ac.refetchesCurrentSource() {
		ac.Replace.ExcludeKeys = mergeSourceKeys(
			ac.Replace.ExcludeKeys,
			sourceKey(deref(track.AudioSourceURL)),
		)
	}
}

func (ac *AcquisitionContext) admitFetched(fetched domain.Grade) error {
	if err := ac.Replace.Gate.AdmitFetched(fetched, ac.SourceFormat, ac.ProbedDuration); err != nil {
		return fmt.Errorf("admit fetched: %w", err)
	}
	return nil
}

func (ac *AcquisitionContext) priorRejected(url string) bool {
	key := sourceKey(url)
	for _, rejected := range ac.PriorRejections {
		if rejected.SourceKey == key && ac.stillJudgedOnTheSameBasis(rejected.Basis) {
			return true
		}
	}
	return false
}

func (ac *AcquisitionContext) stillJudgedOnTheSameBasis(recorded *domain.RejectionBasis) bool {
	if recorded == nil || recorded.ReferenceMBID != ac.Identity.MBID {
		return false
	}
	current := ac.ExpectedLength()
	recordedLength := music.KnownTrackLength(recorded.ExpectedSeconds)
	if !recordedLength.Known() || !current.Known() {
		return !recordedLength.Known() && !current.Known()
	}
	return recordedLength.SameRecording(current)
}

func (ac *AcquisitionContext) Provenance() music.DownloadProvenance {
	switch {
	case ac.BestEffort:
		return music.ProvenanceBestEffort
	case ac.IdentityVerified:
		return music.ProvenanceVerified
	case ac.DurationVerified && ac.lengths().Corroborated():
		return music.ProvenanceCorroborated
	default:
		return music.ProvenanceBestEffort
	}
}

func (ac *AcquisitionContext) StoredLength() music.TrackLength {
	if ac.ProbedDuration.Known() {
		return ac.ProbedDuration
	}
	if ac.Selected == nil {
		return music.TrackLength{}
	}
	return ac.Selected.Duration
}

func (ac *AcquisitionContext) recordRejection(url, title string, source domain.SourceName, stage RejectionStage, reason string) {
	ac.appendRejection(RejectionEntry{URL: url, Title: title, Source: source, Stage: stage, Reason: reason})
}

func (ac *AcquisitionContext) recordUnmeasuredRejection(url, title string, source domain.SourceName, stage RejectionStage, reason string) {
	ac.appendRejection(RejectionEntry{URL: url, Title: title, Source: source, Stage: stage, Reason: reason, Unmeasured: true})
}

func (ac *AcquisitionContext) appendRejection(r RejectionEntry) {
	ac.Rejections = append(ac.Rejections, r)
}

func (ac *AcquisitionContext) rejectionBasis() domain.RejectionBasis {
	return domain.RejectionBasis{ExpectedSeconds: ac.ExpectedLength().Seconds(), ReferenceMBID: ac.Identity.MBID}
}

func (r ReplaceState) allowsRerecording() bool {
	return r.PreservedRef == "" || r.StoredKnownWrong
}

func (r ReplaceState) excludes(url string) bool {
	key := sourceKey(url)
	for _, excluded := range r.ExcludeKeys {
		if excluded == key {
			return true
		}
	}
	return false
}

func (r ReplaceState) isCurrentFile(match domain.RecordingMatch) bool {
	return r.StoredAcoustID != "" && match.AcoustID == r.StoredAcoustID
}

func (r ReplaceState) excludesCandidate(c domain.AudioCandidate) bool {
	return r.excludes(c.URL)
}

func (t TrackRef) RecordingIdentity() music.RecordingIdentity {
	identity := music.RecordingIdentity{
		Title:           t.Title,
		Artist:          t.Artist,
		Album:           t.Album,
		Year:            t.Year,
		ISRC:            t.ISRC,
		RecordingMBID:   string(t.CatalogMBID),
		Position:        music.TrackPosition{Track: t.TrackNumber},
		Explicit:        t.CatalogExplicit,
		DurationSeconds: t.CatalogDuration.Seconds(),
	}
	for _, src := range t.CatalogSources {
		identity.Sources = append(identity.Sources, music.ProviderRef{Provider: src.Provider, ExternalID: string(src.ExternalID), URL: src.URL})
	}
	return identity
}

func startStage(ctx context.Context, ac *AcquisitionContext, now clock.Func, stage string) (context.Context, func(error)) {
	stageCtx, span := telemetry.StartStage(ctx, now, stage)
	return stageCtx, func(err error) {
		ac.Job.Progress().Timing(stage, span.End(err))
	}
}
