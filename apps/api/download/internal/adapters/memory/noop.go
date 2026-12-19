package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"time"
)

type noopAudioIdentifier struct{}

func NoopAudioIdentifier() ports.AudioIdentifier { return noopAudioIdentifier{} }

func (noopAudioIdentifier) Identify(context.Context, string, music.TrackLength) (core.RecordingMatch, error) {
	return core.RecordingMatch{}, core.ErrNoAudioIdentifier
}

type noopRecordingLookup struct{}

func NoopRecordingLookup() ports.RecordingLookup { return noopRecordingLookup{} }

func (noopRecordingLookup) RecordingByMBID(context.Context, core.MBID) (core.RecordingFacts, bool, error) {
	return core.RecordingFacts{}, false, nil
}

type noopISRCLookup struct{}

func NoopISRCLookup() ports.ISRCLookup { return noopISRCLookup{} }

func (noopISRCLookup) RecordingsByISRC(context.Context, core.ISRC) ([]core.ISRCRecording, error) {
	return nil, nil
}

type noopRerecordingLookup struct{}

func NoopRerecordingLookup() ports.RerecordingLookup { return noopRerecordingLookup{} }

func (noopRerecordingLookup) WorkRecordings(context.Context, core.MBID) ([]core.WorkRecording, error) {
	return nil, nil
}

func (noopRerecordingLookup) RecordingDetail(context.Context, core.MBID) (core.RecordingDetail, bool, error) {
	return core.RecordingDetail{}, false, nil
}

type noopRerecordingFinder struct{}

func NoopRerecordingFinder() ports.RerecordingFinder { return noopRerecordingFinder{} }

func (noopRerecordingFinder) FindRerecording(context.Context, core.RerecordingQuery) (core.TrackLabel, bool, error) {
	return core.TrackLabel{}, false, nil
}

type noopAudioTagger struct{}

func NoopAudioTagger() ports.AudioTagger { return noopAudioTagger{} }

func (noopAudioTagger) Tag(context.Context, string, core.TrackTags) error { return nil }

type noopRejectionStore struct{}

func NoopRejectionStore() ports.RejectionStore { return noopRejectionStore{} }

func (noopRejectionStore) Record(context.Context, []core.CandidateRejectionRecord) error {
	return nil
}

func (noopRejectionStore) Active(context.Context, ids.TrackId, time.Time) ([]core.PriorRejection, error) {
	return nil, nil
}

type noopStoredAudioReader struct{}

func NoopStoredAudioReader() ports.StoredAudioReader { return noopStoredAudioReader{} }

func (noopStoredAudioReader) CopyStored(context.Context, core.AudioRef, string) (string, error) {
	return "", core.ErrNoStoredAudioReader
}

type noopVerifySkipRecorder struct{}

func NoopVerifySkipRecorder() ports.VerifySkipRecorder { return noopVerifySkipRecorder{} }

func (noopVerifySkipRecorder) RecordVerifySkip(string) {}

const previewMatcherNotWired = "no preview matcher is wired"

type noopPreviewMatcher struct{}

func NoopPreviewMatcher() ports.PreviewMatcher { return noopPreviewMatcher{} }

func (noopPreviewMatcher) MatchesPreview(context.Context, string, core.PreviewTarget) (core.PreviewComparison, error) {
	return core.PreviewComparison{Unavailable: previewMatcherNotWired}, nil
}

type noopRecordingResolver struct{}

func NoopRecordingResolver() ports.RecordingResolver { return noopRecordingResolver{} }

func (noopRecordingResolver) Resolve(context.Context, music.RecordingIdentity) (core.ResolvedRecording, error) {
	return core.ResolvedRecording{}, nil
}
