package memory

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"slices"
	"sync"
)

var (
	_ ports.FactsReader = (*FactsRepo)(nil)
	_ ports.FactsWriter = (*FactsRepo)(nil)
)

type FactsRepo struct {
	mu   sync.Mutex
	rows map[factKey]*factRow
}

type factKey struct {
	ref   domain.SourceRef
	value string
}

type factRow struct {
	origin    domain.FactOrigin
	retracted bool
}

func (r *FactsRepo) FactsFor(_ context.Context, refs []domain.SourceRef) (map[domain.SourceRef]domain.ItemFacts, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	found := make(map[domain.SourceRef]domain.ItemFacts)
	for _, ref := range refs {
		var facts domain.ItemFacts
		for key, row := range r.rows {
			if key.ref != ref || row.retracted {
				continue
			}
			facts = facts.With(ref.Kind, key.value)
		}
		slices.Sort(facts.ISRCs)
		slices.Sort(facts.UPCs)
		if !facts.Empty() {
			found[ref] = facts
		}
	}
	return found, nil
}

func (r *FactsRepo) Observe(_ context.Context, observations []domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rows == nil {
		r.rows = make(map[factKey]*factRow)
	}
	for _, o := range observations {
		c, ok := o.Cleaned()
		if !ok {
			continue
		}
		values := c.Facts.ISRCs
		if c.Ref.Kind == domain.ResultKindAlbum {
			values = c.Facts.UPCs
		}
		for key, row := range r.rows {
			if key.ref == c.Ref && row.origin == c.Origin && !slices.Contains(values, key.value) {
				row.retracted = true
			}
		}
		for _, v := range values {
			r.rows[factKey{c.Ref, v}] = &factRow{origin: c.Origin}
		}
	}
	return nil
}

func (r *FactsRepo) Rows(ref domain.SourceRef) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for key := range r.rows {
		if key.ref == ref {
			n++
		}
	}
	return n
}
