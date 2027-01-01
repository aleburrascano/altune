package genius

import (
	"altune/api/search/internal/core/unreleased"
)

func normalizeAudioLink(provider, rawURL string) (unreleased.AudioLink, bool) {
	switch unreleased.AudioProvider(provider) {
	case unreleased.AudioProviderYouTube:
		return unreleased.YouTubeLink(rawURL)
	case unreleased.AudioProviderSoundCloud:
		return unreleased.SoundCloudLink(rawURL)
	}
	return unreleased.AudioLink{}, false
}
