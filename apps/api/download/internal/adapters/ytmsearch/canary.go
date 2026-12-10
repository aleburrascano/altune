package ytmsearch

const (
	canarySearchQuery = "Never Gonna Give You Up Rick Astley"
	canaryVideoID     = "dQw4w9WgXcQ"
)

func hasATVSong(songs []Song) bool {
	for _, s := range songs {
		if s.Type == VideoTypeAudioOnly && s.VideoID != "" {
			return true
		}
	}
	return false
}
