package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"altune/api/shared/music"
	"fmt"
	"testing"
)

const (
	benchProviders       = 4
	benchPerProvider     = 28
	benchSharedSongs     = 20
	benchVocabulary      = 40
	benchProviderOffset  = 8
	benchDurationSeconds = 180
)

var benchWords = [benchVocabulary]string{
	"love", "night", "heart", "fire", "rain", "dream", "gold", "river", "blue", "storm",
	"light", "shadow", "summer", "winter", "road", "home", "angel", "wild", "city", "sky",
	"moon", "sun", "star", "ocean", "wind", "stone", "glass", "paper", "silver", "dance",
	"echo", "ghost", "honey", "iron", "jungle", "kiss", "lemon", "mirror", "noise", "velvet",
}

func benchSong(i int) string {
	return fmt.Sprintf("%s %s %s", benchWords[i%benchVocabulary], benchWords[(i*7+3)%benchVocabulary], benchWords[(i*11+5)%benchVocabulary])
}

func benchSlate() [][]domain.SearchResult {
	providers := []domain.Provider{domain.ProviderDeezer, domain.ProviderAppleMusic, domain.ProviderSpotify, domain.ProviderSoundCloud}
	variants := []string{"", " (Remastered)", " - Live", ""}
	slate := make([][]domain.SearchResult, benchProviders)
	for p := range benchProviders {
		for s := range benchPerProvider {
			song := s + p*benchProviderOffset
			if s >= benchSharedSongs {
				song += 1000 * (p + 1)
			}
			r := memory.Track(benchSong(song)+variants[p], fmt.Sprintf("Artist %d", song%5), providers[p])
			r.Sources = []domain.ProviderLink{{Provider: providers[p], ExternalID: domain.ProviderExternalID(fmt.Sprintf("%d-%d", p, s))}}
			r.Duration = music.KnownTrackLength(float64(benchDurationSeconds + song%7 + p))
			if p%2 == 0 {
				r.ISRC = fmt.Sprintf("USRC1%07d", song)
			}
			slate[p] = append(slate[p], r)
		}
	}
	return slate
}

const slateAllocBudget = 35000

func TestRankAsServed_ASlateOf112ItemsStaysInsideItsAllocationBudget(t *testing.T) {
	slate := benchSlate()
	opts := service.RankOptions{Matcher: memory.SyntheticMatcher()}

	allocs := testing.AllocsPerRun(3, func() { service.RankAsServed(slate, "love night heart", opts) })

	if allocs > slateAllocBudget {
		t.Fatalf("ranking 112 items allocated %.0f times, want at most %d: only items that share a title word or a global id may be compared", allocs, slateAllocBudget)
	}
}

func BenchmarkRankAsServed_OneSlateOf112Items(b *testing.B) {
	slate := benchSlate()
	opts := service.RankOptions{Matcher: memory.SyntheticMatcher()}
	b.ReportAllocs()
	for b.Loop() {
		service.RankAsServed(slate, "love night heart", opts)
	}
}
