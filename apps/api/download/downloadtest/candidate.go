package downloadtest

import (
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/core"
	"altune/api/shared/music"
)

type CandidateOption func(*core.AudioCandidate)

func Candidate(url string, opts ...CandidateOption) core.AudioCandidate {
	c := core.AudioCandidate{URL: url, SourceKey: sourcekey.Of(url)}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}

func CandidatePtr(url string, opts ...CandidateOption) *core.AudioCandidate {
	c := Candidate(url, opts...)
	return &c
}

func ResolvedCandidate(url string, opts ...CandidateOption) core.AudioCandidate {
	return Candidate(url, append([]CandidateOption{WithKind(core.KindOfficialAudio)}, opts...)...)
}

func WithTitle(title string) CandidateOption {
	return func(c *core.AudioCandidate) { c.Title = title }
}

func WithDuration(seconds float64) CandidateOption {
	return func(c *core.AudioCandidate) { c.Duration = music.KnownTrackLength(seconds) }
}

func WithChannel(channel string) CandidateOption {
	return func(c *core.AudioCandidate) { c.Channel, c.ChannelFacts = channel, youtube.ChannelFactsOf(channel) }
}

func WithCategories(categories []string) CandidateOption {
	return func(c *core.AudioCandidate) { c.IsMarkedMusic = youtube.IsMusic(categories) }
}

func WithViewCount(views int64) CandidateOption {
	return func(c *core.AudioCandidate) { c.ViewCount = views }
}

func WithSource(source core.SourceName) CandidateOption {
	return func(c *core.AudioCandidate) { c.Source = source }
}

func WithExplicit(explicit bool) CandidateOption {
	return func(c *core.AudioCandidate) { c.Explicit = explicit }
}

func WithObservedOfficialVideo(observed bool) CandidateOption {
	return func(c *core.AudioCandidate) { c.ObservedOfficialVideo = observed }
}

func WithUnplayable(reason string) CandidateOption {
	return func(c *core.AudioCandidate) {
		c.Unplayable, c.UnplayableDetail = reason, ytdlp.UnplayableDetail(reason)
	}
}

func WithArtists(artists []string) CandidateOption {
	return func(c *core.AudioCandidate) { c.Artists = artists }
}

func WithAlbum(album string) CandidateOption {
	return func(c *core.AudioCandidate) { c.Album = album }
}

func WithKind(kind core.CandidateKind) CandidateOption {
	return func(c *core.AudioCandidate) { c.Kind = kind }
}

func BlindingLightsAt(urls ...string) []core.AudioCandidate {
	out := make([]core.AudioCandidate, 0, len(urls))
	for _, url := range urls {
		out = append(out, Candidate(
			url,
			WithTitle("Blinding Lights"),
			WithChannel("The Weeknd - Topic"),
			WithCategories([]string{"Music"}),
		))
	}
	return out
}
