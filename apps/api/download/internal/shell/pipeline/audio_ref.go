package pipeline

import "altune/api/download/internal/core"

func BuildAudioRef(track TrackRef, tempPath string) core.AudioRef {
	return core.NewAudioRef(refNames(track), tempPath)
}

func refNames(track TrackRef) core.AudioRefParts {
	return core.AudioRefParts{UserID: track.UserID, Artist: track.Artist, Album: track.Album, Title: track.Title}
}
