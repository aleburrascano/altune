package domain

import "altune/go-api/internal/shared/music"

type TrackStatus = music.AcquisitionStatus

const (
	TrackPending = music.AcquisitionPending
	TrackReady   = music.AcquisitionReady
	TrackFailed  = music.AcquisitionFailed
)

var TrackStatuses = music.AcquisitionStatuses

func StatusWires(statuses []TrackStatus) []string {
	wires := make([]string, len(statuses))
	for i, s := range statuses {
		wires[i] = s.String()
	}
	return wires
}
