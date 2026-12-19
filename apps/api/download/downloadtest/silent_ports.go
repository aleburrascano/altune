package downloadtest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
)

type silentAudioProber struct{}

func SilentAudioProber() ports.AudioProber { return silentAudioProber{} }

func (silentAudioProber) ProbeDuration(context.Context, string) (music.TrackLength, error) {
	return music.TrackLength{}, core.ErrNoAudioProber
}

func (silentAudioProber) ValidateDecodable(context.Context, string) error { return nil }

type silentAudioRefLookup struct{}

func SilentAudioRefLookup() ports.AudioRefLookup { return silentAudioRefLookup{} }

func (silentAudioRefLookup) AudioRefInUse(context.Context, core.AudioRef, ids.TrackId) (bool, error) {
	return false, nil
}

type silentRecordingSearch struct{}

func SilentRecordingSearch() ports.RecordingSearch { return silentRecordingSearch{} }

func (silentRecordingSearch) SearchRecordings(context.Context, string, int) ([]music.RecordingIdentity, error) {
	return nil, nil
}
