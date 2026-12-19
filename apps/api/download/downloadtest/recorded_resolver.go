package downloadtest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/music"
	"context"
	"slices"
)

func RecordedResolver(hits []music.RecordingIdentity, isrcRecordings []core.ISRCRecording, pinned *core.RecordingFacts) *pipeline.MusicBrainzResolver {
	return pipeline.MustNewMusicBrainzResolver(pipeline.ResolverPorts{
		Search:      recordedSearch(hits),
		ISRC:        recordedISRCLookup(isrcRecordings),
		Recording:   recordedLookupOf(pinned),
		Rerecording: recordedRerecordings{},
	})
}

type recordedRerecordings struct{}

func (recordedRerecordings) WorkRecordings(context.Context, core.MBID) ([]core.WorkRecording, error) {
	return nil, nil
}

func (recordedRerecordings) RecordingDetail(context.Context, core.MBID) (core.RecordingDetail, bool, error) {
	return core.RecordingDetail{}, false, nil
}

type recordedLookup struct {
	facts core.RecordingFacts
	has   bool
}

func recordedLookupOf(pinned *core.RecordingFacts) recordedLookup {
	if pinned == nil {
		return recordedLookup{}
	}
	return recordedLookup{facts: *pinned, has: true}
}

func (l recordedLookup) RecordingByMBID(_ context.Context, mbid core.MBID) (core.RecordingFacts, bool, error) {
	if !l.has || l.facts.MBID != mbid {
		return core.RecordingFacts{}, false, nil
	}
	return l.facts, true, nil
}

type recordedSearch []music.RecordingIdentity

func (s recordedSearch) SearchRecordings(context.Context, string, int) ([]music.RecordingIdentity, error) {
	return slices.Clone(s), nil
}

type recordedISRCLookup []core.ISRCRecording

func (a recordedISRCLookup) RecordingsByISRC(context.Context, string) ([]core.ISRCRecording, error) {
	return slices.Clone(a), nil
}
