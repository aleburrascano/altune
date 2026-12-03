package service

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/music"
	"context"
	"log/slog"
	"strings"
	"unicode/utf8"
)

const (
	correctionCandidates    = 5
	maxCorrectionQueryRunes = 100
	maxCorrectionTokens     = 8
)

func correctable(norm string) bool {
	return norm != "" && utf8.RuneCountInString(norm) <= maxCorrectionQueryRunes
}

type CorrectionService struct {
	vocab ports.SpellingHintsReader
}

func NewCorrectionService(vocab ports.SpellingHintsReader) (*CorrectionService, error) {
	if vocab == nil {
		return nil, domain.ErrVocabularyCollaboratorRequired
	}
	return &CorrectionService{vocab: vocab}, nil
}

type CorrectionResult struct {
	Corrected  string
	Confidence float64
}

func (s *CorrectionService) Correct(ctx context.Context, query string) *CorrectionResult {
	norm := music.NormalizeForMatch(query)
	if !correctable(norm) {
		return nil
	}
	return s.correctWholeQuery(ctx, norm)
}

func (s *CorrectionService) CorrectAggressive(ctx context.Context, query string) *CorrectionResult {
	norm := music.NormalizeForMatch(query)
	if !correctable(norm) {
		return nil
	}
	if result := s.correctWholeQuery(ctx, norm); result != nil {
		return result
	}
	return s.correctTokens(ctx, norm)
}

func (s *CorrectionService) correctWholeQuery(ctx context.Context, norm string) *CorrectionResult {
	candidates, err := s.vocab.FindClosest(ctx, norm, correctionCandidates)
	if err != nil || len(candidates) == 0 {
		return nil
	}
	if isExactVocabMatch(candidates, norm) {
		return nil
	}
	return pickBestCorrection(ctx, norm, candidates)
}

func isExactVocabMatch(candidates []domain.SpellingHintsEntry, norm string) bool {
	for _, c := range candidates {
		if c.TermNorm == norm && c.Kind != domain.VocabKindQuery {
			return true
		}
	}
	return false
}

func (s *CorrectionService) correctTokens(ctx context.Context, queryNorm string) *CorrectionResult {
	tokens := strings.Fields(queryNorm)
	if len(tokens) < 2 || len(tokens) > maxCorrectionTokens {
		return nil
	}

	corrected := make([]string, len(tokens))
	anyChanged := false
	minScore := 1.0

	for i, token := range tokens {
		best := s.correctToken(ctx, token)
		if best == nil {
			corrected[i] = token
			continue
		}
		corrected[i] = music.NormalizeForMatch(best.Corrected)
		anyChanged = true
		minScore = min(minScore, best.Confidence)
	}

	if !anyChanged {
		return nil
	}

	return &CorrectionResult{
		Corrected:  strings.Join(corrected, " "),
		Confidence: minScore,
	}
}

func (s *CorrectionService) correctToken(ctx context.Context, token string) *CorrectionResult {
	if len(token) < 2 {
		return nil
	}

	matches, err := s.vocab.SuggestByPrefix(ctx, token, 1)
	if err != nil {
		slog.DebugContext(ctx, "correction.prefix_lookup_failed", "token", token, logging.KeyError, err)
	}
	if len(matches) > 0 && music.NormalizeForMatch(matches[0].Term) == token {
		return nil
	}

	candidates, err := s.vocab.FindClosest(ctx, token, correctionCandidates)
	if err != nil || len(candidates) == 0 || isExactVocabMatch(candidates, token) {
		return nil
	}

	best := pickBestCorrection(ctx, token, candidates)
	if best == nil {
		return nil
	}
	slog.DebugContext(ctx, "correction.token",
		logging.SearchTextAttr(token),
		slog.Group("corrected", logging.SearchTextAttr(best.Corrected)),
		"confidence", best.Confidence,
	)
	return best
}

func pickBestCorrection(ctx context.Context, queryNorm string, candidates []domain.SpellingHintsEntry) *CorrectionResult {
	var best *CorrectionResult
	bestDist := len([]rune(queryNorm)) + 1
	maxDist := domain.MaxEditDistance(queryNorm)

	for _, c := range candidates {
		if c.TermNorm == queryNorm || music.NormalizeForMatch(c.Term) == queryNorm {
			continue
		}
		dist := music.LevenshteinDistance(queryNorm, c.TermNorm)
		logCandidate(ctx, queryNorm, c, dist)
		if dist <= maxDist && (dist < bestDist || (dist == bestDist && best != nil && c.MatchScore > best.Confidence)) {
			best = &CorrectionResult{
				Corrected:  c.Term,
				Confidence: c.MatchScore,
			}
			bestDist = dist
		}
	}
	return best
}

func logCandidate(ctx context.Context, queryNorm string, c domain.SpellingHintsEntry, dist int) {
	slog.DebugContext(ctx, "correction.candidate",
		logging.SearchTextAttr(queryNorm),
		slog.Group("candidate", logging.SearchTextAttr(c.TermNorm)),
		"distance", dist,
		"score", c.MatchScore,
	)
}
