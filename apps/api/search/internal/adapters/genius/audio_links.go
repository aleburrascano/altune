package genius

import "altune/api/search/internal/core"

func normalizeAudioLink(provider, rawURL string) (core.AudioLink, bool) {
	switch core.AudioProvider(provider) {
	case core.AudioProviderYouTube:
		return core.YouTubeLink(rawURL)
	case core.AudioProviderSoundCloud:
		return core.SoundCloudLink(rawURL)
	}
	return core.AudioLink{}, false
}
