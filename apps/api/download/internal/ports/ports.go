package ports

import (
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"time"
)

type SourceKeyer interface {
	SourceKey(url string) core.SourceKey
}

type CooldownStore interface {
	Reserve(ctx context.Context, trackID ids.TrackId, kind core.CooldownKind, cooldown time.Duration) (at time.Time, ok bool, wait time.Duration, err error)
	Release(ctx context.Context, trackID ids.TrackId, kind core.CooldownKind, at time.Time) error
}

type AudioIdentifier interface {
	Identify(ctx context.Context, filePath string, fullLengthForPreview music.TrackLength) (core.RecordingMatch, error)
}

type TrackRequeuer interface {
	Requeue(ctx context.Context, id ids.TrackId) error
}

type TrackRequeueStep interface {
	RequeueStep(trackIDs []ids.TrackId) database.Step
}

type RequeueRules interface {
	TrackRequeueStep
	StatusRules
}

type LibraryTracks interface {
	AudioRefLookup
	TrackRequeuer
	StatusRules
	Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error)
	Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error
	Fail(ctx context.Context, claim core.TrackClaim, reason string) error
	Refuse(ctx context.Context, claim core.TrackClaim) error
	RevertAt(ctx context.Context, track core.TrackSnapshot) error
}

type TrackNames interface {
	NamesOf(ctx context.Context, userID ids.UserId, trackIDs []ids.TrackId) (map[ids.TrackId]core.TrackName, error)
}

type TrackLibrary interface {
	AudioRefLookup
	TrackRequeuer
	TrackNames
	TrackRequeueStep
	StatusRules
	Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error)
	Complete(ctx context.Context, claim core.TrackClaim, c core.Completion, alongside database.Step) error
	Fail(ctx context.Context, claim core.TrackClaim, reason string) error
	Refuse(ctx context.Context, claim core.TrackClaim) error
	RevertAt(ctx context.Context, track core.TrackSnapshot) error
	EvidenceAccepted(c core.Completion) bool
}

type StatusRules interface {
	Next(from core.TrackStatus, event core.TrackEvent) (core.TrackStatus, error)
	Claimable() []core.TrackStatus
	Upgradable() []core.TrackStatus
}

type OrphanedAudioRecorder interface {
	RecordOrphanedAudio(ctx context.Context, orphan core.OrphanedAudio) error
}

type PreviewMatcher interface {
	MatchesPreview(ctx context.Context, filePath string, target core.PreviewTarget) (core.PreviewComparison, error)
}

type AudioProber interface {
	ProbeDuration(ctx context.Context, filePath string) (music.TrackLength, error)

	ValidateDecodable(ctx context.Context, filePath string) error
}

type DownloadQueue interface {
	UpgradeJobQueue
	QueueDepthReader
	Enqueue(ctx context.Context, trackID ids.TrackId, kind core.JobKind, delay time.Duration) error
	EnqueueAll(ctx context.Context, trackIDs []ids.TrackId, kind core.JobKind) (refused map[ids.TrackId]error, err error)
	Claim(ctx context.Context, lease time.Duration) (core.Job, error)
	Heartbeat(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, lease time.Duration) error
	Release(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration, cause core.ReleaseCause) error
	Settle(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error
}

type QueueFactory func(wake chan<- struct{}, now clock.Func) DownloadQueue

type RetentionPruner interface {
	Prune(ctx context.Context, now time.Time) (int64, error)
}

type UpgradeRecords interface {
	UpgradeStore
	UpgradeState
	InPlaceState
}

type UnqueuedTrackFinder interface {
	FindUnqueued(ctx context.Context, startedBefore time.Time, limit int) ([]core.UnqueuedTrack, error)
}

type RunningJobFinder interface {
	FindRunning(ctx context.Context, userID ids.UserId, limit int) (found []core.RunningJob, total int, err error)
}

type AttemptFinder interface {
	AttemptOf(ctx context.Context, trackID ids.TrackId) (core.Attempt, error)
}

type Database interface {
	UnqueuedTracks() UnqueuedTrackFinder
	RunningJobs() RunningJobFinder
	Attempts() AttemptFinder
	Rejections() RejectionStore
	Outcomes() OutcomeRecorder
	Upgrades() UpgradeRecords
	Cooldowns() CooldownStore
	JobQueue(requeuer RequeueRules) QueueFactory
	JobNotifier(sleep clock.Sleeper) JobNotifier
	Retention() (outcomes, rejections RetentionPruner)
	EventOutbox() EventOutbox
	AcquisitionEvidence() AcquisitionEvidence
}

type UpgradeJobQueue interface {
	ClaimUpgrade(ctx context.Context, lease time.Duration) (core.Job, error)
	VerifyLease(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error
}

type QueueDepthReader interface {
	PendingDepth(ctx context.Context) (pending int, oldestAge time.Duration, err error)
}

type JobNotifier interface {
	Listen(ctx context.Context, wake chan<- struct{})
}

type RecordingLookup interface {
	RecordingByMBID(ctx context.Context, mbid core.MBID) (core.RecordingFacts, bool, error)
}

type RecordingResolver interface {
	Resolve(ctx context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error)
}

type RerecordingFinder interface {
	FindRerecording(ctx context.Context, q core.RerecordingQuery) (core.TrackLabel, bool, error)
}

type RecordingSearch interface {
	SearchRecordings(ctx context.Context, query string, limit int) ([]music.RecordingIdentity, error)
}

type ISRCLookup interface {
	RecordingsByISRC(ctx context.Context, isrc core.ISRC) ([]core.ISRCRecording, error)
}

type RerecordingLookup interface {
	WorkRecordings(ctx context.Context, recordingMBID core.MBID) ([]core.WorkRecording, error)
	RecordingDetail(ctx context.Context, mbid core.MBID) (core.RecordingDetail, bool, error)
}

type RejectionStore interface {
	Record(ctx context.Context, recs []core.CandidateRejectionRecord) error
	Active(ctx context.Context, trackID ids.TrackId, since time.Time) ([]core.PriorRejection, error)
}

type AudioSource interface {
	Name() core.SourceName

	Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error)

	Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error)
}

type PreviewFetcher interface {
	FetchPreview(ctx context.Context, candidate core.AudioCandidate, outDir string, seconds int) (filePath string, err error)
}

type PreviewingSource interface {
	AudioSource
	PreviewFetcher
}

type SourceCheck struct {
	Name string
	Run  func(context.Context) error
}

type SignInReader interface {
	SignedOutSince(ctx context.Context) (time.Time, bool)
}

type SourceOrder struct {
	First      []AudioSource
	Fallback   []AudioSource
	Previewing []PreviewingSource

	Checks              []SourceCheck
	DownloaderInstalled bool
	SignIn              SignInReader
}

func (o SourceOrder) All() []AudioSource {
	return append(append([]AudioSource{}, o.First...), o.Fallback...)
}

type VerifySkipRecorder interface {
	RecordVerifySkip(gate string)
}

type OutcomeRecorder interface {
	Record(ctx context.Context, o core.AcquisitionOutcome) error
}

type PipelineEventRecorder interface {
	Record(ctx context.Context, events ...core.PipelineEvent) error
}

type AcquisitionEvidence interface {
	Evidence(ctx context.Context, trackID ids.TrackId) (core.AcquisitionEvidence, error)
	Stage(trackID ids.TrackId, evidence core.AcquisitionEvidence) database.Step
	RecordInPlaceVerdict(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord, library InPlaceVerdicts) (recorded bool, err error)
}

type EventOutbox interface {
	RetentionPruner
	Stage(events []core.PipelineEvent) database.Step
	Due(ctx context.Context, now time.Time, limit int) ([]core.OutboxEvent, error)
	MarkSent(ctx context.Context, eventIDs []core.PipelineEventID, now time.Time) error
	Defer(ctx context.Context, eventID core.PipelineEventID, until time.Time) error
}

type StoredAudioReader interface {
	CopyStored(ctx context.Context, audioRef core.AudioRef, dir string) (path string, err error)
}

type AudioTagger interface {
	Tag(ctx context.Context, filePath string, tags core.TrackTags) error
}

type ScratchFolder interface {
	Create(pattern string) (string, error)
	Remove(path string) error
	Size(path string) (int64, error)
	SweepAbandoned(ctx context.Context, abandonedBefore time.Time) int
}

type InPlaceStore interface {
	RecordInPlace(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord) (recorded bool, err error)
	NoteInPlaceError(ctx context.Context, trackID ids.TrackId) (errCount int, err error)
}

type InPlaceVerdicts interface {
	LockCheckedFile(trackID ids.TrackId, audioRef core.AudioRef) database.Step
	MirrorInPlaceVerdict(trackID ids.TrackId, record core.InPlaceRecord, grade core.Grade) database.Step
}

type InPlaceState interface {
	RecordInPlaceState(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord) error
	NoteInPlaceError(ctx context.Context, trackID ids.TrackId) (int, error)
}

type UpgradeStore interface {
	Candidates(ctx context.Context, selection core.UpgradeSelection) ([]core.UpgradeCandidate, error)
	NoteAttempt(ctx context.Context, trackID ids.TrackId, attempt core.UpgradeAttempt) (tries int, err error)
	GiveUp(ctx context.Context, trackID ids.TrackId, generation int, reason string) error
}

type UpgradeState interface {
	State(ctx context.Context, trackID ids.TrackId) (core.UpgradeStateSnapshot, error)
	SettleAcquisition(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, settlement core.UpgradeSettlement) error
}

type AudioWriter interface {
	Exists(ctx context.Context, audioRef core.AudioRef) (bool, error)
	Store(ctx context.Context, sourcePath string, audioRef core.AudioRef) error
	Delete(ctx context.Context, audioRef core.AudioRef) error
}

type AudioRefLookup interface {
	AudioRefInUse(ctx context.Context, audioRef core.AudioRef, excludeTrackID ids.TrackId) (bool, error)
}
