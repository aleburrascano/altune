package ports

import (
	"altune/api/download/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"encoding/json"
	"time"
)

type EvidenceCodec interface {
	Encode(evidence domain.AcquisitionEvidence) (json.RawMessage, error)
	Decode(raw json.RawMessage) (domain.AcquisitionEvidence, error)
	DecodeInPlace(raw json.RawMessage) (domain.InPlaceEvidence, error)
	UpgradeHistory(raw json.RawMessage) (domain.UpgradeHistory, error)
	MergeUpgradeState(trackEvidence, state json.RawMessage) (json.RawMessage, error)
}

type CooldownStore interface {
	Reserve(ctx context.Context, trackID ids.TrackId, kind domain.CooldownKind, cooldown time.Duration) (at time.Time, ok bool, wait time.Duration, err error)
	Release(ctx context.Context, trackID ids.TrackId, kind domain.CooldownKind, at time.Time) error
}

type AudioIdentifier interface {
	Identify(ctx context.Context, filePath string, fullLengthForPreview music.TrackLength) (domain.RecordingMatch, error)
}

type TrackRequeuer interface {
	Requeue(ctx context.Context, id ids.TrackId) error
}

type TrackRequeueStep interface {
	RequeueStep(trackIDs []ids.TrackId) database.Step
}

type QueueTracks interface {
	TrackRequeueStep
	StatusRules
}

type LibraryTracks interface {
	AudioRefLookup
	TrackRequeuer
	StatusRules
	Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*domain.TrackSnapshot, error)
	Complete(ctx context.Context, id ids.TrackId, userId ids.UserId, fence domain.ClaimNumber, c domain.Completion) error
	Fail(ctx context.Context, id ids.TrackId, userId ids.UserId, fence domain.ClaimNumber, reason string) error
	RevertAt(ctx context.Context, track domain.TrackSnapshot) error
}

type TrackLibrary interface {
	LibraryTracks
	TrackRequeueStep
	EvidenceAccepted(c domain.Completion) bool
}

type StatusRules interface {
	Next(from domain.TrackStatus, event domain.TrackEvent) (domain.TrackStatus, error)
	Claimable() []domain.TrackStatus
	Retryable() []domain.TrackStatus
	Upgradable() []domain.TrackStatus
}

type OrphanedAudioRecorder interface {
	RecordOrphanedAudio(ctx context.Context, orphan domain.OrphanedAudio) error
}

type PreviewMatcher interface {
	MatchesPreview(ctx context.Context, filePath string, target domain.PreviewTarget) (domain.PreviewComparison, error)
}

type AudioProber interface {
	ProbeDuration(ctx context.Context, filePath string) (music.TrackLength, error)

	ValidateDecodable(ctx context.Context, filePath string) error
}

type DownloadQueue interface {
	UpgradeJobQueue
	QueueDepthReader
	Enqueue(ctx context.Context, trackID ids.TrackId, kind domain.JobKind, delay time.Duration) error
	EnqueueAll(ctx context.Context, trackIDs []ids.TrackId, kind domain.JobKind) (refused map[ids.TrackId]error, err error)
	Claim(ctx context.Context, lease time.Duration) (domain.Job, error)
	Heartbeat(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber, lease time.Duration) error
	Release(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber, delay time.Duration) error
	Settle(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber) error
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
	FindUnqueued(ctx context.Context, startedBefore time.Time, limit int) ([]domain.UnqueuedTrack, error)
}

type Database interface {
	UnqueuedTracks() UnqueuedTrackFinder
	Rejections() RejectionStore
	Outcomes() OutcomeRecorder
	Upgrades() UpgradeRecords
	Cooldowns() CooldownStore
	JobQueue(requeuer QueueTracks) QueueFactory
	JobNotifier(sleep clock.Sleeper) JobNotifier
	Retention() (outcomes, rejections RetentionPruner)
	EventOutbox() EventOutbox
}

type UpgradeJobQueue interface {
	ClaimUpgrade(ctx context.Context, lease time.Duration) (domain.Job, error)
	VerifyLease(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber) error
}

type QueueDepthReader interface {
	PendingDepth(ctx context.Context) (pending int, oldestAge time.Duration, err error)
}

type JobNotifier interface {
	Listen(ctx context.Context, wake chan<- struct{})
}

type RecordingLookup interface {
	RecordingByMBID(ctx context.Context, mbid domain.MBID) (domain.RecordingFacts, bool, error)
}

type RecordingResolver interface {
	Resolve(ctx context.Context, q music.RecordingIdentity) (domain.ResolvedRecording, error)
}

type RerecordingFinder interface {
	FindRerecording(ctx context.Context, q domain.RerecordingQuery) (domain.TrackLabel, bool, error)
}

type RecordingSearch interface {
	SearchRecordings(ctx context.Context, query string, limit int) ([]music.RecordingIdentity, error)
}

type ISRCLookup interface {
	RecordingsByISRC(ctx context.Context, isrc string) ([]domain.ISRCRecording, error)
}

type RerecordingLookup interface {
	WorkRecordings(ctx context.Context, recordingMBID domain.MBID) ([]domain.WorkRecording, error)
	RecordingDetail(ctx context.Context, mbid domain.MBID) (domain.RecordingDetail, bool, error)
}

type RejectionStore interface {
	Record(ctx context.Context, recs []domain.CandidateRejectionRecord) error
	Active(ctx context.Context, trackID ids.TrackId, since time.Time) ([]domain.PriorRejection, error)
}

type AudioSource interface {
	Name() domain.SourceName

	Find(ctx context.Context, req domain.FindRequest) ([]domain.AudioCandidate, error)

	Fetch(ctx context.Context, candidate domain.AudioCandidate, outDir string) (domain.FetchedAudio, error)
}

type PreviewFetcher interface {
	FetchPreview(ctx context.Context, candidate domain.AudioCandidate, outDir string, seconds int) (filePath string, err error)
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

	Checks         []SourceCheck
	YtDlpInstalled bool
	SignIn         SignInReader
}

func (t SourceOrder) All() []AudioSource {
	return append(append([]AudioSource{}, t.First...), t.Fallback...)
}

type VerifySkipRecorder interface {
	RecordVerifySkip(gate string)
}

type OutcomeRecorder interface {
	Record(ctx context.Context, o domain.AcquisitionOutcome) error
}

type PipelineEventRecorder interface {
	Record(ctx context.Context, events ...domain.PipelineEvent) error
}

type EventOutbox interface {
	RetentionPruner
	Stage(events []domain.PipelineEvent) database.Step
	Due(ctx context.Context, now time.Time, limit int) ([]domain.OutboxEvent, error)
	MarkSent(ctx context.Context, eventIDs []string, now time.Time) error
	Defer(ctx context.Context, eventID string, until time.Time) error
}

type StoredAudioReader interface {
	CopyStored(ctx context.Context, audioRef, dir string) (path string, err error)
}

type AudioTagger interface {
	Tag(ctx context.Context, filePath string, tags domain.TrackTags) error
}

type ScratchFolder interface {
	Create(pattern string) (string, error)
	Remove(path string) error
	Size(path string) (int64, error)
	SweepAbandoned(ctx context.Context, abandonedBefore time.Time) int
}

type InPlaceStore interface {
	RecordInPlace(ctx context.Context, trackID ids.TrackId, record domain.InPlaceRecord) (recorded bool, err error)
	NoteInPlaceError(ctx context.Context, trackID ids.TrackId) (errCount int, err error)
}

type InPlaceVerdicts interface {
	RecordInPlaceVerdict(ctx context.Context, trackID ids.TrackId, record domain.InPlaceRecord) (recorded bool, err error)
}

type InPlaceState interface {
	RecordInPlaceState(ctx context.Context, trackID ids.TrackId, generation int, basis string, bitErrorRate float64) error
	NoteInPlaceError(ctx context.Context, trackID ids.TrackId) (int, error)
}

type UpgradeStore interface {
	Candidates(ctx context.Context, selection domain.UpgradeSelection) ([]domain.UpgradeCandidate, error)
	NoteAttempt(ctx context.Context, trackID ids.TrackId, attempt domain.UpgradeAttempt) (tries int, err error)
	GiveUp(ctx context.Context, trackID ids.TrackId, generation int, reason string) error
}

type UpgradeState interface {
	State(ctx context.Context, trackID ids.TrackId) (domain.UpgradeStateSnapshot, error)
	SettleAcquisition(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber, rejectedSourceKeys []string, evidence domain.EvidenceFate) error
}

type AudioWriter interface {
	Exists(ctx context.Context, audioRef string) (bool, error)
	Store(ctx context.Context, sourcePath string, audioRef string) error
	Delete(ctx context.Context, audioRef string) error
}

type AudioRefLookup interface {
	AudioRefInUse(ctx context.Context, audioRef string, excludeTrackID ids.TrackId) (bool, error)
}
