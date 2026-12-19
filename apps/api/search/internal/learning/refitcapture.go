package learning

import (
	"altune/api/search/internal/core"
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

var tappedKinds = core.ResultKindSet{core.ResultKindTrack: true, core.ResultKindAlbum: true, core.ResultKindArtist: true}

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
	label     core.TrainingLabel
	searchID  core.SearchID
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
	groups    [][]core.SearchResult
	status    answerStatus
	group     string
	relevance core.Relevance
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

func pendingOf(signals core.Signals, have map[core.TrainingKey]bool) []pendingTap {
	var pending []pendingTap
	for _, t := range signals.Taps {
		key := core.TrainingKey{SearchID: t.SearchID, Signature: t.Signature, Label: core.TrainingLabelTap}
		if !have[key] {
			pending = append(pending, pendingTap{label: core.TrainingLabelTap, searchID: t.SearchID, queryNorm: t.QueryNorm, kind: t.Kind, signature: t.Signature, position: t.Position, at: t.At})
		}
	}
	for _, f := range signals.Refusals {
		key := core.TrainingKey{SearchID: f.SearchID, Signature: f.Signature, Label: core.TrainingLabelRefusal}
		if !have[key] {
			pending = append(pending, pendingTap{label: core.TrainingLabelRefusal, searchID: f.SearchID, queryNorm: f.QueryNorm, signature: f.Signature, at: f.At})
		}
	}
	slices.SortStableFunc(pending, func(a, b pendingTap) int { return a.at.Compare(b.at) })
	return pending
}

func (c *Collector) capture(ctx context.Context, pending []pendingTap, sum *captureSummary) error {
	book := map[string]bookedAnswer{}
	var batch []core.TrainingRecord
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

func (c *Collector) recordOf(ctx context.Context, book map[string]bookedAnswer, p pendingTap, sum *captureSummary) (core.TrainingRecord, error) {
	answer, err := c.booked(ctx, book, p.queryNorm)
	if errors.Is(err, errLaneClosed) {
		sum.stopped = true
		return core.TrainingRecord{}, nil
	}
	if err != nil {
		return core.TrainingRecord{}, err
	}
	if answer.status == incomplete {
		sum.skipped++
		return core.TrainingRecord{}, nil
	}
	return core.TrainingRecord{
		SearchID: p.searchID, Label: p.label, Kind: p.kind, Signature: p.signature, Position: p.position, At: p.at,
		Group: answer.group, Providers: answer.groups, Relevance: answer.relevance,
	}, nil
}

func (c *Collector) store(ctx context.Context, batch []core.TrainingRecord, sum *captureSummary) error {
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
	text := core.SearchText(queryNorm)
	var groups [][]core.SearchResult
	for _, provider := range c.d.Providers {
		results, status, err := c.ask(ctx, provider, text)
		if err != nil || status == incomplete {
			return bookedAnswer{status: incomplete}, err
		}
		if len(results) > 0 {
			groups = append(groups, results)
		}
	}
	return bookedAnswer{groups: groups, status: answered, group: core.GroupOf(groups), relevance: core.RelevanceOf(queryNorm, groups)}, nil
}

func (c *Collector) ask(ctx context.Context, provider ports.SearchProvider, text string) ([]core.SearchResult, answerStatus, error) {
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

func (c *Collector) factsOf(ctx context.Context, batch []core.TrainingRecord) (map[core.SourceRef]core.ItemFacts, error) {
	refs := map[core.SourceRef]bool{}
	for _, rec := range batch {
		for _, ref := range core.MissingFacts(rec.Providers) {
			refs[ref] = true
		}
	}
	return readFacts(ctx, c.d.Facts, refs)
}

func (c *Collector) capturePages(ctx context.Context, sum *captureSummary) error {
	return pageCapturer{c.d}.run(ctx, sum)
}

func readFacts(ctx context.Context, reader ports.FactsReader, refs map[core.SourceRef]bool) (map[core.SourceRef]core.ItemFacts, error) {
	found := map[core.SourceRef]core.ItemFacts{}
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

func factsAmong(groups [][]core.SearchResult, found map[core.SourceRef]core.ItemFacts) map[string]core.ItemFacts {
	facts := map[string]core.ItemFacts{}
	for _, ref := range core.MissingFacts(groups) {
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

func sortedRefs(set map[core.SourceRef]bool) []core.SourceRef {
	refs := make([]core.SourceRef, 0, len(set))
	for ref := range set {
		refs = append(refs, ref)
	}
	slices.SortFunc(refs, func(a, b core.SourceRef) int {
		return strings.Compare(refKey(a), refKey(b))
	})
	return refs
}

func refKey(ref core.SourceRef) string {
	return ref.Provider.String() + "\x00" + string(ref.ExternalID) + "\x00" + ref.Kind.String()
}
