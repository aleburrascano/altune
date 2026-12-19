package memory

import (
	"altune/api/search/internal/core"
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
	ref   core.SourceRef
	value string
}

type factRow struct {
	origin    core.FactOrigin
	retracted bool
}

func (r *FactsRepo) FactsFor(_ context.Context, refs []core.SourceRef) (map[core.SourceRef]core.ItemFacts, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	found := make(map[core.SourceRef]core.ItemFacts)
	for _, ref := range refs {
		var facts core.ItemFacts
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

func (r *FactsRepo) Observe(_ context.Context, observations []core.Observation) error {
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
		if c.Ref.Kind == core.ResultKindAlbum {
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

func (r *FactsRepo) Rows(ref core.SourceRef) int {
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
