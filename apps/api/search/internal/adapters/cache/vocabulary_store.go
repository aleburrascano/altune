package cache

import (
	"altune/api/search/internal/domain"
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const (
	vocabTermsKey   = "discovery:vocab:v1:terms"
	vocabLexKey     = "discovery:vocab:v1:lex"
	vocabTriPrefix  = "discovery:vocab:v1:tri:"
	vocabEntryPfx   = "discovery:vocab:v1:entry:"
	vocabMetaPrefix = "discovery:vocab:v1:meta:"
	memberSep       = "\x00"
	vocabEntryTTL   = 90 * 24 * time.Hour
	memberFields    = 3
)

type NormalizeFunc func(string) string

type MetaphoneFunc func(string) string

type RedisVocabularyStore struct {
	redisJSON
	normalize NormalizeFunc
	metaphone MetaphoneFunc
}

func NoMetaphone(string) string { return "" }

func NewVocabularyStore(
	client *goredis.Client,
	signal *Signal,
	normalize NormalizeFunc,
	metaphone MetaphoneFunc,
) (*RedisVocabularyStore, error) {
	if normalize == nil || metaphone == nil {
		return nil, domain.ErrVocabularyStoreCollaboratorRequired
	}
	base, err := newRedisJSON(client, signal)
	if err != nil {
		return nil, err
	}
	return &RedisVocabularyStore{
		redisJSON: base,
		normalize: normalize,
		metaphone: metaphone,
	}, nil
}

func (s *RedisVocabularyStore) buildNorm(e domain.SpellingHintsEntry) string {
	if e.TermNorm != "" {
		return e.TermNorm
	}
	return s.normalize(e.Term)
}

func (s *RedisVocabularyStore) normalizeTerm(term string) string {
	return s.normalize(term)
}

type vocabEntryData struct {
	Term       string `json:"term"`
	Kind       string `json:"kind"`
	Popularity int64  `json:"popularity"`
}

func encodeMember(norm, term, kind string) string {
	return norm + memberSep + term + memberSep + kind
}

func decodeMember(member string) (norm, term, kind string) {
	parts := strings.SplitN(member, memberSep, memberFields)
	if len(parts) != memberFields {
		return "", "", ""
	}
	return parts[0], parts[1], parts[2]
}

func (s *RedisVocabularyStore) FindClosest(
	ctx context.Context,
	query string,
	limit int,
) ([]domain.SpellingHintsEntry, error) {
	if s.disabled() {
		return nil, nil
	}
	return s.fuzzySearch(ctx, query, limit)
}

func (s *RedisVocabularyStore) fuzzySearch(
	ctx context.Context,
	query string,
	limit int,
) ([]domain.SpellingHintsEntry, error) {
	norm := s.normalizeTerm(query)
	q := NewQuery(norm)
	if len(q.Trigrams()) == 0 {
		return nil, nil
	}
	candidates, err := s.trigramCandidates(ctx, q.Trigrams())
	if err != nil {
		return nil, err
	}

	phoneticSet := s.addPhoneticCandidates(ctx, norm, candidates)

	return s.topMatchingEntries(ctx, candidates, q, limit, phoneticSet)
}

func (s *RedisVocabularyStore) addPhoneticCandidates(
	ctx context.Context,
	norm string,
	candidates map[string]int,
) map[string]bool {
	code := s.metaphone(norm)
	if code == "" {
		return nil
	}
	phoneticSet := s.metaphoneCandidatesLogged(ctx, code)
	for phonetic := range phoneticSet {
		if _, exists := candidates[phonetic]; !exists {
			candidates[phonetic] = 0
		}
	}
	return phoneticSet
}

func (s *RedisVocabularyStore) metaphoneCandidatesLogged(ctx context.Context, code string) map[string]bool {
	set, err := s.metaphoneCandidates(ctx, code)
	if err != nil {
		s.signal.failure(ctx, kindVocab, opGet, err)
	}
	return set
}

func (s *RedisVocabularyStore) metaphoneCandidates(
	ctx context.Context,
	code string,
) (map[string]bool, error) {
	members, err := s.scanCapped(ctx, vocabMetaPrefix+code, 0, vocabPhoneticCandidateCap)
	if err != nil {
		return nil, err
	}
	result := make(map[string]bool, len(members))
	for _, m := range members {
		result[m] = true
	}
	return result, nil
}

func (s *RedisVocabularyStore) scanCapped(
	ctx context.Context,
	key string,
	cursor uint64,
	readCap int,
) ([]string, error) {
	var members []string
	for len(members) < readCap {
		page, next, err := s.client.SScan(ctx, key, cursor, "", int64(readCap)).Result()
		if err != nil {
			return nil, fmt.Errorf("scan vocabulary set %s: %w", key, err)
		}
		members = append(members, page...)
		if next == 0 {
			break
		}
		cursor = next
	}
	return capMembers(members, readCap), nil
}

func (s *RedisVocabularyStore) trigramCandidates(
	ctx context.Context,
	queryTrigrams []string,
) (map[string]int, error) {
	keys := trigramLookupKeys(queryTrigrams)
	cmds := make([]*goredis.ScanCmd, len(keys))
	_, pipeErr := s.client.Pipelined(ctx, func(pipe goredis.Pipeliner) error {
		for i, key := range keys {
			cmds[i] = pipe.SScan(ctx, key, 0, "", vocabTrigramSetReadCap)
		}
		return nil
	})
	if pipeErr != nil {
		s.signal.failure(ctx, kindVocab, opGet, pipeErr)
	}
	candidates := map[string]int{}
	for i, cmd := range cmds {
		for _, m := range s.trigramMembers(ctx, keys[i], cmd) {
			candidates[m]++
		}
	}
	return topSharedCandidates(candidates), nil
}

func (s *RedisVocabularyStore) trigramMembers(ctx context.Context, key string, first *goredis.ScanCmd) []string {
	page, cursor := first.Val()
	if cursor == 0 || len(page) >= vocabTrigramSetReadCap {
		return capMembers(page, vocabTrigramSetReadCap)
	}
	rest, err := s.scanCapped(ctx, key, cursor, vocabTrigramSetReadCap-len(page))
	if err != nil {
		s.signal.failure(ctx, kindVocab, opGet, err)
		return page
	}
	return append(page, rest...)
}

func (s *RedisVocabularyStore) topMatchingEntries(
	ctx context.Context,
	candidates map[string]int,
	q Query,
	limit int,
	phoneticSet map[string]bool,
) ([]domain.SpellingHintsEntry, error) {
	survivors := survivingNorms(candidates, q, phoneticSet)
	return topFuzzyCandidates(s.loadEntries(ctx, survivors), limit), nil
}

func (s *RedisVocabularyStore) loadEntries(
	ctx context.Context,
	survivors []scoredNorm,
) []fuzzyCandidate {
	if len(survivors) == 0 {
		return nil
	}
	keys := make([]string, len(survivors))
	for i, survivor := range survivors {
		keys[i] = vocabEntryPfx + survivor.norm
	}
	raw, err := s.client.MGet(ctx, keys...).Result()
	if err != nil || len(raw) != len(survivors) {
		return nil
	}
	return decodeFuzzyCandidates(survivors, raw)
}

func (s *RedisVocabularyStore) Add(ctx context.Context, entry domain.SpellingHintsEntry) error {
	if s.disabled() {
		return nil
	}
	return s.indexEntry(ctx, entry)
}

func (s *RedisVocabularyStore) BulkAdd(ctx context.Context, entries []domain.SpellingHintsEntry) error {
	if s.disabled() || len(entries) == 0 {
		return nil
	}
	pipe := s.client.Pipeline()
	for _, e := range entries {
		norm := s.buildNorm(e)
		if !domain.IsIndexableVocabularyTerm(e.Term, norm) {
			continue
		}
		if err := overwriteEntryInPipeline(pipe, ctx, norm, e, s.metaphone); err != nil {
			return err
		}
	}
	if pipe.Len() == 0 {
		return nil
	}
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("write vocabulary entries: %w", err)
	}
	return nil
}

func (s *RedisVocabularyStore) indexEntry(
	ctx context.Context,
	entry domain.SpellingHintsEntry,
) error {
	norm := s.buildNorm(entry)
	if !domain.IsIndexableVocabularyTerm(entry.Term, norm) {
		return nil
	}
	pipe := s.client.Pipeline()
	if err := keepHigherEntryInPipeline(pipe, ctx, norm, entry, s.metaphone); err != nil {
		return err
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("index one vocabulary entry: %w", err)
	}
	return nil
}

func (s *RedisVocabularyStore) Trim(ctx context.Context, maxEntries int) error {
	if s.disabled() || maxEntries <= 0 {
		return nil
	}
	for range vocabTrimAttempts {
		err := s.client.Watch(ctx, func(tx *goredis.Tx) error {
			return s.trimTx(ctx, tx, maxEntries)
		}, vocabTermsKey)
		if errors.Is(err, goredis.TxFailedErr) {
			continue
		}
		if err != nil {
			return fmt.Errorf("vocab trim: %w", err)
		}
		return nil
	}
	return fmt.Errorf("vocab trim: terms kept changing across %d attempts: %w", vocabTrimAttempts, goredis.TxFailedErr)
}

func (s *RedisVocabularyStore) trimTx(ctx context.Context, tx *goredis.Tx, maxEntries int) error {
	count, err := tx.ZCard(ctx, vocabTermsKey).Result()
	if err != nil {
		return fmt.Errorf("vocab trim: card: %w", err)
	}
	overflow := int(count) - maxEntries
	if overflow <= 0 {
		return nil
	}
	members, err := tx.ZRange(ctx, vocabTermsKey, 0, int64(overflow-1)).Result()
	if err != nil {
		return fmt.Errorf("vocab trim: range: %w", err)
	}
	_, err = tx.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		for _, member := range members {
			norm, _, _ := decodeMember(member)
			if norm == "" {
				continue
			}
			s.queueEvict(ctx, pipe, norm, member)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("vocab trim: evict: %w", err)
	}
	return nil
}

func (s *RedisVocabularyStore) queueEvict(ctx context.Context, pipe goredis.Pipeliner, norm, member string) {
	pipe.ZRem(ctx, vocabTermsKey, member)
	pipe.ZRem(ctx, vocabLexKey, member)
	for _, tri := range Trigrams(norm) {
		pipe.SRem(ctx, vocabTriPrefix+tri, norm)
	}
	if code := s.metaphone(norm); code != "" {
		pipe.SRem(ctx, vocabMetaPrefix+code, norm)
	}
	pipe.Del(ctx, vocabEntryPfx+norm)
}

func (s *RedisVocabularyStore) SuggestByPrefix(
	ctx context.Context,
	prefix string,
	limit int,
) ([]domain.SpellingHintsEntry, error) {
	if s.disabled() {
		return nil, nil
	}
	return s.prefixSearch(ctx, prefix, limit)
}

func (s *RedisVocabularyStore) prefixSearch(
	ctx context.Context,
	prefix string,
	limit int,
) ([]domain.SpellingHintsEntry, error) {
	norm := s.normalizeTerm(prefix)
	members, err := s.lexRangeMembers(ctx, norm)
	if err != nil {
		return nil, err
	}
	return s.membersToSortedEntries(ctx, members, limit), nil
}

func (s *RedisVocabularyStore) lexRangeMembers(
	ctx context.Context,
	normPrefix string,
) ([]string, error) {
	if normPrefix == "" {
		return s.topByScore(ctx)
	}
	lo := "[" + normPrefix
	hi := "[" + normPrefix + "\xff"
	members, err := s.client.ZRangeArgs(ctx, goredis.ZRangeArgs{
		Key:    vocabLexKey,
		ByLex:  true,
		Start:  lo,
		Stop:   hi,
		Offset: 0,
		Count:  vocabPrefixScanCap,
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("read vocabulary terms with prefix %q: %w", normPrefix, err)
	}
	return members, nil
}

func (s *RedisVocabularyStore) topByScore(ctx context.Context) ([]string, error) {
	members, err := s.client.ZRangeArgs(ctx, goredis.ZRangeArgs{
		Key:     vocabTermsKey,
		ByScore: true,
		Rev:     true,
		Start:   "+inf",
		Stop:    "-inf",
		Offset:  0,
		Count:   100,
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("read top vocabulary terms: %w", err)
	}
	return members, nil
}

func (s *RedisVocabularyStore) membersToSortedEntries(
	ctx context.Context,
	members []string,
	limit int,
) []domain.SpellingHintsEntry {
	entries := make([]domain.SpellingHintsEntry, 0, len(members))
	for _, m := range members {
		norm, term, kind := decodeMember(m)
		if norm == "" {
			continue
		}
		entries = append(entries, domain.SpellingHintsEntry{
			Term:     term,
			TermNorm: norm,
			Kind:     domain.SpellingHintsKind(kind),
		})
	}
	s.attachScores(ctx, entries)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Popularity > entries[j].Popularity
	})
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	return entries
}

func (s *RedisVocabularyStore) attachScores(ctx context.Context, entries []domain.SpellingHintsEntry) {
	if len(entries) == 0 {
		return
	}
	members := make([]string, len(entries))
	for i := range entries {
		members[i] = encodeMember(entries[i].TermNorm, entries[i].Term, string(entries[i].Kind))
	}
	scores, err := s.client.ZMScore(ctx, vocabTermsKey, members...).Result()
	if err != nil || len(scores) != len(entries) {
		return
	}
	for i := range entries {
		entries[i].Popularity = int64(scores[i])
	}
}

const vocabPrefixScanCap = 200
