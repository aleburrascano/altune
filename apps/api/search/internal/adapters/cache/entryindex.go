package cache

import (
	"altune/api/search/internal/domain"
	"context"
	"encoding/json"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

func overwriteEntryInPipeline(
	pipe goredis.Pipeliner,
	ctx context.Context,
	norm string,
	entry domain.SpellingHintsEntry,
	metaphone MetaphoneFunc,
) error {
	encoded, err := encodeEntryData(entry)
	if err != nil {
		return err
	}
	member := encodeMember(norm, entry.Term, string(entry.Kind))
	pipe.ZAdd(ctx, vocabTermsKey, goredis.Z{Score: float64(entry.Popularity), Member: member})
	pipe.Set(ctx, vocabEntryPfx+norm, encoded, vocabEntryTTL)
	addEntryIndexes(pipe, ctx, norm, member, metaphone)
	return nil
}

func keepHigherEntryInPipeline(
	pipe goredis.Pipeliner,
	ctx context.Context,
	norm string,
	entry domain.SpellingHintsEntry,
	metaphone MetaphoneFunc,
) error {
	encoded, err := encodeEntryData(entry)
	if err != nil {
		return err
	}
	member := encodeMember(norm, entry.Term, string(entry.Kind))
	pipe.ZAddGT(ctx, vocabTermsKey, goredis.Z{Score: float64(entry.Popularity), Member: member})
	pipe.SetNX(ctx, vocabEntryPfx+norm, encoded, vocabEntryTTL)
	addEntryIndexes(pipe, ctx, norm, member, metaphone)
	return nil
}

func encodeEntryData(entry domain.SpellingHintsEntry) ([]byte, error) {
	encoded, err := json.Marshal(vocabEntryData{
		Term:       entry.Term,
		Kind:       string(entry.Kind),
		Popularity: entry.Popularity,
	})
	if err != nil {
		return nil, fmt.Errorf("encode vocabulary entry %q: %w", entry.Term, err)
	}
	return encoded, nil
}

func addEntryIndexes(pipe goredis.Pipeliner, ctx context.Context, norm, member string, metaphone MetaphoneFunc) {
	pipe.ZAdd(ctx, vocabLexKey, goredis.Z{Score: 0, Member: member})
	for _, tri := range Trigrams(norm) {
		pipe.SAdd(ctx, vocabTriPrefix+tri, norm)
	}
	if code := metaphone(norm); code != "" {
		pipe.SAdd(ctx, vocabMetaPrefix+code, norm)
	}
}

const vocabTrimAttempts = 5
