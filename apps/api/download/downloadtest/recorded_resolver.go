package downloadtest

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/pipeline"
	"altune/api/shared/music"
	"context"
	"slices"
)

func RecordedResolver(hits []music.RecordingIdentity, isrcRecordings []domain.ISRCRecording, pinned *domain.RecordingFacts) *pipeline.MusicBrainzResolver {
	return pipeline.MustNewMusicBrainzResolver(pipeline.ResolverPorts{
		Search:      recordedSearch(hits),
		ISRC:        recordedISRCLookup(isrcRecordings),
		Recording:   recordedLookupOf(pinned),
		Rerecording: recordedRerecordings{},
	})
}

type recordedRerecordings struct{}

func (recordedRerecordings) WorkRecordings(context.Context, domain.MBID) ([]domain.WorkRecording, error) {
	return nil, nil
}

func (recordedRerecordings) RecordingDetail(context.Context, domain.MBID) (domain.RecordingDetail, bool, error) {
	return domain.RecordingDetail{}, false, nil
}

type recordedLookup struct {
	facts domain.RecordingFacts
	has   bool
}

func recordedLookupOf(pinned *domain.RecordingFacts) recordedLookup {
	if pinned == nil {
		return recordedLookup{}
	}
	return recordedLookup{facts: *pinned, has: true}
}

func (l recordedLookup) RecordingByMBID(_ context.Context, mbid domain.MBID) (domain.RecordingFacts, bool, error) {
	if !l.has || l.facts.MBID != mbid {
		return domain.RecordingFacts{}, false, nil
	}
	return l.facts, true, nil
}

type recordedSearch []music.RecordingIdentity

func (s recordedSearch) SearchRecordings(context.Context, string, int) ([]music.RecordingIdentity, error) {
	return slices.Clone(s), nil
}

type recordedISRCLookup []domain.ISRCRecording

func (a recordedISRCLookup) RecordingsByISRC(context.Context, string) ([]domain.ISRCRecording, error) {
	return slices.Clone(a), nil
}
