package handler

type (
	SaveQueueRequest         = saveQueueRequest
	SaveQueuePositionRequest = saveQueuePositionRequest
	QueueSourceKind          = queueSourceKind
	QueueSourceRequest       = queueSourceRequest
	QueueStateResponse       = queueStateResponse
	CurrentTrackResponse     = currentTrackResponse
	RepeatModeName           = repeatModeName
)

var NewQueueSourceDTO = newQueueSourceDTO

const (
	RepeatModeOff = repeatModeOff
	RepeatModeAll = repeatModeAll
	RepeatModeOne = repeatModeOne
)

const (
	QueueSourceKindLibrary  = queueSourceKindLibrary
	QueueSourceKindPlaylist = queueSourceKindPlaylist
	QueueSourceKindSearch   = queueSourceKindSearch
)
