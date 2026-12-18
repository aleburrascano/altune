package matching

import (
	"altune/api/download/internal/domain"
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

	vevoChannelScore  = 0.8
	otherChannelScore = 0.3
	nonMusicScore     = 0.2
	looseLengthScore  = 0.5
)

type entry struct {
	ident          float64
	meta           float64
	durationDelta  float64
	qualDistance   int
	isOtherVersion bool
	artistMatch    bool
	uploader       string
	featMatch      bool
	explicitFits   bool
	candidate      domain.AudioCandidate
}

func score(track RankTrack, c domain.AudioCandidate, maxViews int64) entry {
	uploader := UploaderOf(track.Artist, c)
	return entry{
		ident:         identityScore(track.Title, track.Artist, c.Title),
		meta:          metadataRank(c, uploader, track.ExpectedLength, maxViews),
		durationDelta: durationDelta(track.ExpectedLength, c.Duration.Seconds()),
		qualDistance:  qualifierDistance(track.Title, c.Title),
		artistMatch:   artistMatchesCandidate(track.Artist, c),
		uploader:      uploader,
		featMatch:     featureMatch(track.Title, c.Title),
		explicitFits:  c.Explicit == domain.PrefersExplicit(track.CatalogExplicit),
		candidate:     c,
	}
}

func maxViewCount(candidates []domain.AudioCandidate) int64 {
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

func metadataRank(c domain.AudioCandidate, uploader string, expectedLength float64, maxViews int64) float64 {
	channel := channelScore(uploader, c.Channel)
	category := categoryScore(c.Categories)
	length := durationScore(expectedLength, c.Duration.Seconds())
	views := viewScore(c.ViewCount, maxViews)
	return channelWeight*channel + lengthWeight*length + categoryWeight*category + viewsWeight*views
}

func channelScore(uploader, channel string) float64 {
	if uploader == ChannelTopic || uploader == ChannelArtist {
		return 1.0
	}
	if strings.Contains(strings.ToLower(channel), "vevo") {
		return vevoChannelScore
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
	case domain.LengthTight.Agrees(expected, actual):
		return 1.0
	case domain.LengthLoose.Agrees(expected, actual):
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
