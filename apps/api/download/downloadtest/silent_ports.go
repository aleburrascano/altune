package downloadtest

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
)

type silentAudioProber struct{}

func SilentAudioProber() ports.AudioProber { return silentAudioProber{} }

func (silentAudioProber) ProbeDuration(context.Context, string) (music.TrackLength, error) {
	return music.TrackLength{}, domain.ErrNoAudioProber
}

func (silentAudioProber) ValidateDecodable(context.Context, string) error { return nil }

type silentAudioRefLookup struct{}

func SilentAudioRefLookup() ports.AudioRefLookup { return silentAudioRefLookup{} }

func (silentAudioRefLookup) AudioRefInUse(context.Context, string, ids.TrackId) (bool, error) {
	return false, nil
}

type silentRecordingSearch struct{}

func SilentRecordingSearch() ports.RecordingSearch { return silentRecordingSearch{} }

func (silentRecordingSearch) SearchRecordings(context.Context, string, int) ([]music.RecordingIdentity, error) {
	return nil, nil
}
