package matching

import (
	"altune/api/download/internal/core"
	"fmt"
	"math"
	"strings"
)

type RankTrack struct {
	Title           string
	Artist          string
	ExpectedSeconds float64
	CatalogExplicit *bool
}

type RankStage string

const (
	StageIdentity  RankStage = "identity"
	StageQualifier RankStage = "qualifier"
	StageDRM       RankStage = core.UnplayableDRM
	StagePreview   RankStage = core.UnplayablePreview
)

type RankRefusal struct {
	Candidate core.AudioCandidate
	Stage     RankStage
	Reason    string
}

type RankEvaluation struct {
	Candidate         core.AudioCandidate
	IdentityScore     float64
	MetadataRank      float64
	QualifierDistance int
	IsOfficial        bool
	ArtistMatch       bool
	FeatureMatch      bool
}

const (
	identityScoreScale = 10
	metadataRankScale  = 1000
)

func evaluationOf(e entry) RankEvaluation {
	return RankEvaluation{
		Candidate:         e.candidate,
		IdentityScore:     math.Round(e.identityScore*identityScoreScale) / identityScoreScale,
		MetadataRank:      math.Round(e.metadataRank*metadataRankScale) / metadataRankScale,
		QualifierDistance: e.qualDistance,
		IsOfficial:        e.channelClass == ChannelOfficial,
		ArtistMatch:       e.artistMatch,
		FeatureMatch:      e.featMatch,
	}
}

func Rank(track RankTrack, candidates []core.AudioCandidate) (ranked []core.AudioCandidate, refused []RankRefusal, evaluated []RankEvaluation) {
	maxViews := maxViewCount(candidates)
	var b buckets
	for _, c := range candidates {
		if refusal, kept := b.place(track, c, maxViews); !kept {
			refused = append(refused, refusal)
		}
	}
	return b.ranked(), refused, b.evaluated
}

type buckets struct {
	resolved, official, other []entry
	evaluated                 []RankEvaluation
}

func (b *buckets) place(track RankTrack, c core.AudioCandidate, maxViews int64) (RankRefusal, bool) {
	if c.Unplayable != "" {
		return RankRefusal{Candidate: c, Stage: unplayableStage(c.Unplayable), Reason: "soundcloud " + c.Unplayable}, false
	}
	e := score(track, c, maxViews)
	b.evaluated = append(b.evaluated, evaluationOf(e))
	if carriesUnrequestedRerecording(track.Title, c.Title) {
		return qualifierRefusal(c, []string{"re-recorded"}), false
	}
	if c.IsResolved() {
		b.resolved = append(b.resolved, e)
		return RankRefusal{}, true
	}
	return b.placeUnresolved(track, e)
}

func (b *buckets) placeUnresolved(track RankTrack, e entry) (RankRefusal, bool) {
	if e.identityScore < identityMin && !e.artistMatch {
		return identityRefusal(e), false
	}
	veto, qualifiers := UnrequestedQualifiers(track.Title, track.Artist, e.candidate.Title)
	if len(veto) > 0 {
		return qualifierRefusal(e.candidate, veto), false
	}
	e.isOtherVersion = len(qualifiers) > 0
	switch e.channelClass {
	case ChannelOfficial:
		b.official = append(b.official, e)
	default:
		b.other = append(b.other, e)
	}
	return RankRefusal{}, true
}

func (b *buckets) ranked() []core.AudioCandidate {
	var ranked []core.AudioCandidate
	ranked = appendSorted(ranked, b.resolved, compareResolved)
	ranked = appendSorted(ranked, b.official, compareOfficial)
	return appendSorted(ranked, b.other, compareOther)
}

func unplayableStage(reason string) RankStage {
	if reason == core.UnplayablePreview {
		return StagePreview
	}
	return StageDRM
}

func qualifierRefusal(c core.AudioCandidate, veto []string) RankRefusal {
	return RankRefusal{Candidate: c, Stage: StageQualifier, Reason: "unrequested " + strings.Join(veto, ", ")}
}

func identityRefusal(e entry) RankRefusal {
	return RankRefusal{
		Candidate: e.candidate,
		Stage:     StageIdentity,
		Reason:    fmt.Sprintf("identity %.0f below threshold %.0f", e.identityScore, identityMin),
	}
}
