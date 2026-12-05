package downloadtest

import "altune/api/download/internal/adapters/ytmsearch"

const VideoTypeAudioOnly = ytmsearch.VideoTypeAudioOnly

var (
	NewYtmSearch  = ytmsearch.New
	ParseYtmSongs = ytmsearch.ParseSongs
)
