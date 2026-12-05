package domain

import "altune/api/shared/music"

type TrackEvent = music.AcquisitionEvent

const (
	EventMarkReady       = music.EventMarkReady
	EventReplaceAudio    = music.EventReplaceAudio
	EventMarkFailed      = music.EventMarkFailed
	EventFailPending     = music.EventFailPending
	EventRevertToPending = music.EventRevertToPending
)

var TrackEvents = music.AcquisitionEvents
