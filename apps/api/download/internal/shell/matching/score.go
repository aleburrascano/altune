package matching

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"math"
	"regexp"
	"slices"
	"strings"
)

const (
	identityMin        = 60.0
	titleOnlyPenalty   = 0.6
	musicCategory      = "Music"
	unknownSignalScore = 0.5

	channelWeight  = 0.45
	lengthWeight   = 0.25
	categoryWeight = 0.20
	viewsWeight    = 0.10

	labelNetworkChannelScore = 0.8
	otherChannelScore        = 0.3
	nonMusicScore            = 0.2
	looseLengthScore         = 0.5
)

type entry struct {
	identityScore  float64
	metadataRank   float64
	durationDelta  float64
	qualDistance   int
	isOtherVersion bool
	artistMatch    bool
	channelClass   string
	featMatch      bool
	explicitFits   bool
	candidate      core.AudioCandidate
}

func score(track RankTrack, c core.AudioCandidate, maxViews int64) entry {
	channelClass := ChannelClassOf(track.Artist, c)
	signals := metadataSignals{
		channel:  channelScore(channelClass, c.ChannelFacts),
		length:   durationScore(track.ExpectedSeconds, c.Duration.Seconds()),
		category: categoryScore(c.Categories),
		views:    viewScore(c.ViewCount, maxViews),
	}
	return entry{
		identityScore: identityScore(track.Title, track.Artist, c.Title),
		metadataRank:  signals.rank(),
		durationDelta: durationDelta(track.ExpectedSeconds, c.Duration.Seconds()),
		qualDistance:  qualifierDistance(track.Title, c.Title),
		artistMatch:   artistMatchesCandidate(track.Artist, c),
		channelClass:  channelClass,
		featMatch:     featureMatch(track.Title, c.Title),
		explicitFits:  c.Explicit == core.PrefersExplicit(track.CatalogExplicit),
		candidate:     c,
	}
}

func maxViewCount(candidates []core.AudioCandidate) int64 {
	var maxViews int64
	for _, c := range candidates {
		maxViews = max(maxViews, c.ViewCount)
	}
	return maxViews
}

func identityScore(trackTitle, trackArtist, candidateTitle string) float64 {
	candidate := music.NormalizeForMatch(candidateTitle)
	combined := music.TokenSortRatio(music.NormalizeForMatch(trackArtist+" "+trackTitle), candidate)
	titleOnly := music.TokenSortRatio(music.NormalizeForMatch(trackTitle), candidate)
	best := math.Max(combined, titleOnly*titleOnlyPenalty)
	for _, name := range bracketedNames(trackTitle) {
		best = math.Max(best, music.TokenSortRatio(music.NormalizeForMatch(trackArtist+" "+name), candidate))
	}
	return best
}

var (
	titleBracketRe  = regexp.MustCompile(`\(([^()]*)\)|\[([^\[\]]*)\]`)
	versionNumberRe = regexp.MustCompile(`(?i)\b(?:v|ver|version)\s*\d{1,2}\b`)
)

const nameVersionLabel = "version"

var placeholderTitleWords = map[string]bool{
	"freestyle": true, "untitled": true, "unknown": true, "unreleased": true,
	"leak": true, "leaked": true, "snippet": true, "demo": true, "id": true,
}

var creditWords = map[string]bool{"with": true, "w": true, "prod": true, "produced": true}

func bracketedNames(title string) []string {
	if !isPlaceholderTitle(music.NormalizeForMatch(title)) {
		return nil
	}
	var names []string
	for _, group := range titleBracketRe.FindAllStringSubmatch(title, -1) {
		if name := bracketedName(group[1] + group[2]); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func isPlaceholderTitle(normalized string) bool {
	words := strings.Fields(normalized)
	if len(words) == 0 || !slices.ContainsFunc(words, func(w string) bool { return placeholderTitleWords[w] }) {
		return false
	}
	for _, word := range words {
		if !placeholderTitleWords[word] && !isNumber(word) {
			return false
		}
	}
	return true
}

func isNumber(word string) bool {
	return strings.Trim(word, "0123456789") == ""
}

func bracketedName(inner string) string {
	tokens := music.TitleTokens(versionNumberRe.ReplaceAllString(music.StripFeatureCredits(inner), " "))
	if len(tokens) == 0 || creditWords[tokens[0]] || isPlaceholderTitle(strings.Join(tokens, " ")) {
		return ""
	}
	if _, rerecorded := music.StripRerecordingPhrases(tokens); rerecorded {
		return ""
	}
	for _, phrase := range music.MatchVersionPhrases(tokens) {
		if phrase.Label != "" && phrase.Label != nameVersionLabel {
			return ""
		}
	}
	return strings.Join(music.StripVersionPhrases(tokens), " ")
}

type metadataSignals struct {
	channel  float64
	length   float64
	category float64
	views    float64
}

func (s metadataSignals) rank() float64 {
	return channelWeight*s.channel + lengthWeight*s.length + categoryWeight*s.category + viewsWeight*s.views
}

func channelScore(channelClass string, channel core.ChannelFacts) float64 {
	if channelClass == ChannelOfficial || channelClass == ChannelArtist {
		return 1.0
	}
	if channel.IsLabelNetwork {
		return labelNetworkChannelScore
	}
	return otherChannelScore
}

func categoryScore(categories []string) float64 {
	if slices.Contains(categories, musicCategory) {
		return 1.0
	}
	return nonMusicScore
}

func durationScore(expected, actual float64) float64 {
	if expected == 0 || actual == 0 {
		return unknownSignalScore
	}
	switch {
	case core.LengthTight.Agrees(expected, actual):
		return 1.0
	case core.LengthLoose.Agrees(expected, actual):
		return looseLengthScore
	default:
		return 0.0
	}
}

func viewScore(viewCount, maxViews int64) float64 {
	if maxViews == 0 {
		return unknownSignalScore
	}
	return float64(viewCount) / float64(maxViews)
}

func durationDelta(expected, actual float64) float64 {
	if expected <= 0 || actual <= 0 {
		return math.MaxFloat64
	}
	return math.Abs(expected - actual)
}
