package matching

import (
	"altune/api/download/internal/core"
	"strings"
)

const (
	ChannelOfficial = "topic"
	ChannelArtist   = "artist"
	ChannelOther    = "other"
)

const topicChannelSuffix = "- Topic"

func ChannelClassOf(trackArtist string, c core.AudioCandidate) string {
	if c.Kind == core.KindCatalogPin {
		return ChannelOfficial
	}
	switch {
	case isCreditedKind(c.Kind):
		return creditedClass(trackArtist, c.Artists)
	case artistMatchesChannel(trackArtist, c.Channel) && strings.HasSuffix(c.Channel, topicChannelSuffix):
		return ChannelOfficial
	case artistMatchesChannel(trackArtist, c.Channel):
		return ChannelArtist
	default:
		return ChannelOther
	}
}

func artistMatchesCandidate(trackArtist string, c core.AudioCandidate) bool {
	if c.Kind == core.KindCatalogPin {
		return true
	}
	if isCreditedKind(c.Kind) {
		return core.Credits(c.Artists, trackArtist)
	}
	return artistMatchesChannel(trackArtist, c.Channel)
}

func isCreditedKind(kind core.CandidateKind) bool {
	return kind == core.KindOfficialAudio || kind == core.KindPinnedVideo
}

func creditedClass(trackArtist string, credited []string) string {
	if core.Credits(credited, trackArtist) {
		return ChannelOfficial
	}
	return ChannelOther
}

func artistMatchesChannel(trackArtist, channel string) bool {
	name := compactCreditKey(strings.TrimSuffix(channel, topicChannelSuffix))
	for _, credited := range creditedArtists(trackArtist) {
		want := compactCreditKey(credited)
		if want != "" && (name == want || name == want+"vevo" || name == want+"official") {
			return true
		}
	}
	return false
}

func creditedArtists(credit string) []string {
	spelled := strings.ReplaceAll(credit, "$", "s")
	names := []string{spelled}
	for _, part := range core.SplitCredit(spelled) {
		names = append(names, core.CreditKey(part))
	}
	return names
}

func compactCreditKey(name string) string {
	return strings.ReplaceAll(core.CreditKey(name), " ", "")
}
