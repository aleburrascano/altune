package cache

import (
	"altune/api/search/internal/domain"
	"encoding/json"
	"sort"
)

const vocabPhoneticCandidateCap = 64

const vocabTrigramSetReadCap = 512

func capMembers(members []string, readCap int) []string {
	if len(members) > readCap {
		return members[:readCap]
	}
	return members
}

const vocabTrigramLookupCap = 64

func trigramLookupKeys(queryTrigrams []string) []string {
	if len(queryTrigrams) > vocabTrigramLookupCap {
		queryTrigrams = queryTrigrams[:vocabTrigramLookupCap]
	}
	keys := make([]string, 0, len(queryTrigrams))
	for _, tri := range queryTrigrams {
		keys = append(keys, vocabTriPrefix+tri)
	}
	return keys
}

type sharedCandidate struct {
	norm   string
	shared int
}

const vocabFuzzyPrefilterCap = 256

func topSharedCandidates(candidates map[string]int) map[string]int {
	if len(candidates) <= vocabFuzzyPrefilterCap {
		return candidates
	}
	top := make(map[string]int, vocabFuzzyPrefilterCap)
	for _, c := range rankedByShared(candidates)[:vocabFuzzyPrefilterCap] {
		top[c.norm] = c.shared
	}
	return top
}

func rankedByShared(candidates map[string]int) []sharedCandidate {
	ranked := make([]sharedCandidate, 0, len(candidates))
	for norm, shared := range candidates {
		ranked = append(ranked, sharedCandidate{norm: norm, shared: shared})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].shared > ranked[j].shared })
	return ranked
}

type scoredNorm struct {
	norm  string
	score float64
}

type fuzzyCandidate struct {
	entry domain.SpellingHintsEntry
	score float64
}

func survivingNorms(
	candidates map[string]int,
	q Query,
	phoneticSet map[string]bool,
) []scoredNorm {
	survivors := make([]scoredNorm, 0, len(candidates))
	for norm, shared := range candidates {
		score, survives := scoreNorm(q, norm, shared, phoneticSet)
		if !survives {
			continue
		}
		survivors = append(survivors, scoredNorm{norm: norm, score: score})
	}
	return survivors
}

func scoreNorm(q Query, norm string, shared int, phoneticSet map[string]bool) (float64, bool) {
	if phoneticSet[norm] {
		return q.ScorePhonetic(norm, shared), true
	}
	return q.Score(norm, shared)
}

func decodeFuzzyCandidates(survivors []scoredNorm, raw []any) []fuzzyCandidate {
	loaded := make([]fuzzyCandidate, 0, len(survivors))
	for i, survivor := range survivors {
		entry, decoded := decodeEntry(raw[i])
		if !decoded {
			continue
		}
		entry.TermNorm = survivor.norm
		loaded = append(loaded, fuzzyCandidate{entry: entry, score: survivor.score})
	}
	return loaded
}

func decodeEntry(raw any) (domain.SpellingHintsEntry, bool) {
	blob, isString := raw.(string)
	if !isString {
		return domain.SpellingHintsEntry{}, false
	}
	var stored vocabEntryData
	if err := json.Unmarshal([]byte(blob), &stored); err != nil {
		return domain.SpellingHintsEntry{}, false
	}
	return domain.SpellingHintsEntry{
		Term:       stored.Term,
		Kind:       domain.SpellingHintsKind(stored.Kind),
		Popularity: stored.Popularity,
	}, true
}

func topFuzzyCandidates(scored []fuzzyCandidate, limit int) []domain.SpellingHintsEntry {
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})
	if limit > 0 && len(scored) > limit {
		scored = scored[:limit]
	}
	results := make([]domain.SpellingHintsEntry, len(scored))
	for i, c := range scored {
		c.entry.MatchScore = c.score
		results[i] = c.entry
	}
	return results
}
