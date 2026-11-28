package handler

type (
	SaveQueueRequest         = saveQueueRequest
	SaveQueuePositionRequest = saveQueuePositionRequest
	QueueSourceKind          = queueSourceKind
	QueueSourceRequest       = queueSourceRequest
	QueueStateResponse       = queueStateResponse
	CurrentTrackResponse     = currentTrackResponse
)

var NewQueueSourceDTO = newQueueSourceDTO

const (
	QueueSourceKindLibrary  = queueSourceKindLibrary
	QueueSourceKindPlaylist = queueSourceKindPlaylist
	QueueSourceKindSearch   = queueSourceKindSearch
)
