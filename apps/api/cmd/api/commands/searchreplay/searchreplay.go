package searchreplay

import (
	"altune/api/search"
	"altune/api/shared/clock"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

const captureLimit = 50

type (
	Tap    = search.ReplayTap
	Record = search.ReplayRecord
	Fact   = search.ReplayFact
)

type Answerer interface {
	ProviderAnswers(ctx context.Context, query *search.SearchQuery) [][]search.SearchResult
}

type Pacing struct {
	Gap   time.Duration
	Sleep clock.Sleeper
	Stop  func() error
}

func (p Pacing) Stopped() error {
	if p.Stop == nil {
		return nil
	}
	if err := p.Stop(); err != nil {
		return fmt.Errorf("stop the run: %w", err)
	}
	return nil
}

func Capture(ctx context.Context, answerer Answerer, pacing Pacing, in io.Reader, out io.Writer) (int, error) {
	taps, err := search.ReadReplayTaps(in)
	if err != nil {
		return 0, fmt.Errorf("read the taps: %w", err)
	}
	enc := json.NewEncoder(out)
	kinds := search.ResultKindSet{search.ResultKindTrack: true, search.ResultKindAlbum: true, search.ResultKindArtist: true}
	for i, tap := range taps {
		if err := pacing.Before(ctx, i); err != nil {
			return i, err
		}
		query, err := search.NewSearchQuery(tap.QueryNorm, kinds, captureLimit)
		if err != nil {
			return i, fmt.Errorf("query %q: %w", tap.QueryNorm, err)
		}
		record := Record{Tap: tap, Providers: answerer.ProviderAnswers(ctx, query)}
		if err := pacing.Stopped(); err != nil {
			return i, err
		}
		if err := enc.Encode(record); err != nil {
			return i, fmt.Errorf("write record: %w", err)
		}
	}
	return len(taps), nil
}

func (p Pacing) Before(ctx context.Context, index int) error {
	if err := p.Stopped(); err != nil {
		return err
	}
	if index == 0 {
		return nil
	}
	if err := p.Sleep(ctx, p.Gap); err != nil {
		return fmt.Errorf("pace capture: %w", err)
	}
	return nil
}
