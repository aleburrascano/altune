package handler

type (
	SaveQueueRequest         = saveQueueRequest
	SaveQueuePositionRequest = saveQueuePositionRequest
	QueueSourceKind          = queueSourceKind
	QueueSourceRequest       = queueSourceRequest
	QueueSourceDTO           = queueSourceDTO
	QueueStateResponse       = queueStateResponse
	CurrentTrackResponse     = currentTrackResponse
)

const (
	QueueSourceKindLibrary  = queueSourceKindLibrary
	QueueSourceKindPlaylist = queueSourceKindPlaylist
	QueueSourceKindSearch   = queueSourceKindSearch
)
