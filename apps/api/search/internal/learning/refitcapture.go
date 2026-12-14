package learning

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
)

var (
	errCaptureDeps = errors.New("capture: a collaborator or setting is missing")
	errLaneClosed  = errors.New("capture: a host closed its background lane")
)

const captureBatch = 25

var tappedKinds = domain.ResultKindSet{domain.ResultKindTrack: true, domain.ResultKindAlbum: true, domain.ResultKindArtist: true}

type CaptureDeps struct {
	Taps        ports.TapReader
	Training    ports.TrainingStore
	Facts       ports.FactsReader
	Providers   []ports.SearchProvider
	Lister      ports.ReleaseLister
	Lane        ports.RefitLane
	Logger      *slog.Logger
	CallTimeout time.Duration
}

type Collector struct {
	d CaptureDeps
}

func NewCollector(d CaptureDeps) (*Collector, error) {
	missing := d.Taps == nil || d.Training == nil || d.Facts == nil || d.Lister == nil || d.Lane == nil ||
		d.Logger == nil || len(d.Providers) == 0 || d.CallTimeout <= 0
	if missing {
		return nil, errCaptureDeps
	}
	return &Collector{d: d}, nil
}

type captureSummary struct {
	pending, captured, skipped int
	pages, pagesSkipped, lost  int
	stopped                    bool
}

type pendingTap struct {
	label     domain.TrainingLabel
	searchID  domain.SearchID
	queryNorm string
	kind      string
	signature string
	position  int
	at        time.Time
}

type answerStatus int

const (
	answered answerStatus = iota
	incomplete
)

type bookedAnswer struct {
	groups    [][]domain.SearchResult
	status    answerStatus
	group     string
	relevance domain.Relevance
}

func (c *Collector) Run(ctx context.Context) error {
	signals, err := c.d.Taps.Signals(ctx)
	if err != nil {
		return fmt.Errorf("read the taps: %w", err)
	}
	have, err := c.d.Training.CapturedKeys(ctx)
	if err != nil {
		return fmt.Errorf("read the captured keys: %w", err)
	}
	pending := pendingOf(signals, have)
	sum := captureSummary{pending: len(pending), lost: signals.Lost}
	err = c.capture(ctx, pending, &sum)
	if err == nil && !sum.stopped {
		err = c.capturePages(ctx, &sum)
	}
	c.report(ctx, sum)
	return err
}

func pendingOf(signals domain.Signals, have map[domain.TrainingKey]bool) []pendingTap {
	var pending []pendingTap
	for _, t := range signals.Taps {
		key := domain.TrainingKey{SearchID: t.SearchID, Signature: t.Signature, Label: domain.TrainingLabelTap}
		if !have[key] {
			pending = append(pending, pendingTap{label: domain.TrainingLabelTap, searchID: t.SearchID, queryNorm: t.QueryNorm, kind: t.Kind, signature: t.Signature, position: t.Position, at: t.At})
		}
	}
	for _, f := range signals.Refusals {
		key := domain.TrainingKey{SearchID: f.SearchID, Signature: f.Signature, Label: domain.TrainingLabelRefusal}
		if !have[key] {
			pending = append(pending, pendingTap{label: domain.TrainingLabelRefusal, searchID: f.SearchID, queryNorm: f.QueryNorm, signature: f.Signature, at: f.At})
		}
	}
	slices.SortStableFunc(pending, func(a, b pendingTap) int { return a.at.Compare(b.at) })
	return pending
}

func (c *Collector) capture(ctx context.Context, pending []pendingTap, sum *captureSummary) error {
	book := map[string]bookedAnswer{}
	var batch []domain.TrainingRecord
	for _, p := range pending {
		rec, err := c.recordOf(ctx, book, p, sum)
		if sum.stopped {
			break
		}
		if err != nil {
			return err
		}
		if rec.Group == "" {
			continue
		}
		batch = append(batch, rec)
		if len(batch) < captureBatch {
			continue
		}
		if err := c.store(ctx, batch, sum); err != nil {
			return err
		}
		batch = nil
	}
	return c.store(ctx, batch, sum)
}

func (c *Collector) recordOf(ctx context.Context, book map[string]bookedAnswer, p pendingTap, sum *captureSummary) (domain.TrainingRecord, error) {
	answer, err := c.booked(ctx, book, p.queryNorm)
	if errors.Is(err, errLaneClosed) {
		sum.stopped = true
		return domain.TrainingRecord{}, nil
	}
	if err != nil {
		return domain.TrainingRecord{}, err
	}
	if answer.status == incomplete {
		sum.skipped++
		return domain.TrainingRecord{}, nil
	}
	return domain.TrainingRecord{
		SearchID: p.searchID, Label: p.label, Kind: p.kind, Signature: p.signature, Position: p.position, At: p.at,
		Group: answer.group, Providers: answer.groups, Relevance: answer.relevance,
	}, nil
}

func (c *Collector) store(ctx context.Context, batch []domain.TrainingRecord, sum *captureSummary) error {
	if len(batch) == 0 {
		return nil
	}
	facts, err := c.factsOf(ctx, batch)
	if err != nil {
		return err
	}
	for i := range batch {
		batch[i].Facts = factsAmong(batch[i].Providers, facts)
	}
	if err := c.d.Training.AddRecords(ctx, batch); err != nil {
		return fmt.Errorf("store the training records: %w", err)
	}
	sum.captured += len(batch)
	return nil
}

func (c *Collector) booked(ctx context.Context, book map[string]bookedAnswer, queryNorm string) (bookedAnswer, error) {
	if answer, ok := book[queryNorm]; ok {
		return answer, nil
	}
	answer, err := c.answerFor(ctx, queryNorm)
	if err != nil {
		return bookedAnswer{}, err
	}
	book[queryNorm] = answer
	return answer, nil
}

func (c *Collector) answerFor(ctx context.Context, queryNorm string) (bookedAnswer, error) {
	text := domain.SearchText(queryNorm)
	var groups [][]domain.SearchResult
	for _, provider := range c.d.Providers {
		results, status, err := c.ask(ctx, provider, text)
		if err != nil || status == incomplete {
			return bookedAnswer{status: incomplete}, err
		}
		if len(results) > 0 {
			groups = append(groups, results)
		}
	}
	return bookedAnswer{groups: groups, status: answered, group: domain.GroupOf(groups), relevance: domain.RelevanceOf(queryNorm, groups)}, nil
}

func (c *Collector) ask(ctx context.Context, provider ports.SearchProvider, text string) ([]domain.SearchResult, answerStatus, error) {
	callCtx, cancel := context.WithTimeout(c.d.Lane.Enter(ctx), c.d.CallTimeout)
	defer cancel()
	results, err := provider.Search(callCtx, text, tappedKinds)
	switch {
	case err == nil:
		return results, answered, nil
	case ctx.Err() != nil:
		return nil, incomplete, fmt.Errorf("capture stopped: %w", ctx.Err())
	case c.d.Lane.Closed(err):
		return nil, incomplete, errLaneClosed
	}
	return nil, incomplete, nil
}

func (c *Collector) factsOf(ctx context.Context, batch []domain.TrainingRecord) (map[domain.SourceRef]domain.ItemFacts, error) {
	refs := map[domain.SourceRef]bool{}
	for _, rec := range batch {
		for _, ref := range domain.MissingFacts(rec.Providers) {
			refs[ref] = true
		}
	}
	return readFacts(ctx, c.d.Facts, refs)
}

func (c *Collector) capturePages(ctx context.Context, sum *captureSummary) error {
	return pageCapturer{c.d}.run(ctx, sum)
}

func readFacts(ctx context.Context, reader ports.FactsReader, refs map[domain.SourceRef]bool) (map[domain.SourceRef]domain.ItemFacts, error) {
	found := map[domain.SourceRef]domain.ItemFacts{}
	for batch := range slices.Chunk(sortedRefs(refs), lookupBatch) {
		part, err := reader.FactsFor(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("read the item facts: %w", err)
		}
		for ref, facts := range part {
			found[ref] = facts
		}
	}
	return found, nil
}

func factsAmong(groups [][]domain.SearchResult, found map[domain.SourceRef]domain.ItemFacts) map[string]domain.ItemFacts {
	facts := map[string]domain.ItemFacts{}
	for _, ref := range domain.MissingFacts(groups) {
		if item, ok := found[ref]; ok && !item.Empty() {
			facts[string(ref.Provider)+":"+string(ref.ExternalID)] = item
		}
	}
	if len(facts) == 0 {
		return nil
	}
	return facts
}

func (c *Collector) report(ctx context.Context, s captureSummary) {
	c.d.Logger.InfoContext(ctx, "search.refit: capture finished",
		"pending", s.pending, "captured", s.captured, "skipped", s.skipped,
		"pages", s.pages, "pages_skipped", s.pagesSkipped, "lost_before_capture", s.lost, "stopped_by_closed_lane", s.stopped)
}

func sortedRefs(set map[domain.SourceRef]bool) []domain.SourceRef {
	refs := make([]domain.SourceRef, 0, len(set))
	for ref := range set {
		refs = append(refs, ref)
	}
	slices.SortFunc(refs, func(a, b domain.SourceRef) int {
		return strings.Compare(refKey(a), refKey(b))
	})
	return refs
}

func refKey(ref domain.SourceRef) string {
	return ref.Provider.String() + "\x00" + string(ref.ExternalID) + "\x00" + ref.Kind.String()
}
