package core

import "altune/api/shared/ids"

const RunningDownloadsLimit = 500

type RunningJob struct {
	TrackID     ids.TrackId
	ClaimNumber ClaimNumber
}

type TrackName struct {
	Title  string
	Artist string
}

type RunningDownload struct {
	TrackID ids.TrackId
	TrackName
	Stage string
}

type RunningDownloads struct {
	Items   []RunningDownload
	HasMore bool
	Total   int
}
