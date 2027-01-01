package memory

import (
	"altune/api/search/internal/core/catalog"
	"context"
	"slices"
	"sync"
)

type DumpedRow struct {
	Table string
	Row   catalog.Fields
}

type CatalogDump struct {
	Origin catalog.Origin
	Rows   []DumpedRow
	Err    error
}

func (d *CatalogDump) Stream(ctx context.Context, visit func(table string, row catalog.Row) error) (catalog.Origin, error) {
	for _, r := range d.Rows {
		if err := refusal(ctx, nil); err != nil {
			return catalog.Origin{}, err
		}
		if err := visit(r.Table, r.Row); err != nil {
			return catalog.Origin{}, err
		}
	}
	if d.Err != nil {
		return catalog.Origin{}, d.Err
	}
	return d.Origin, nil
}

type CatalogFeed struct {
	mu      sync.Mutex
	asked   []catalog.Sequence
	Packets map[catalog.Sequence]catalog.Packet
	Errs    map[catalog.Sequence]error
}

func (f *CatalogFeed) Asked() []catalog.Sequence {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.asked)
}

func (f *CatalogFeed) Packet(ctx context.Context, n catalog.Sequence) (catalog.Packet, error) {
	if err := refusal(ctx, nil); err != nil {
		return catalog.Packet{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, n)
	if err := f.Errs[n]; err != nil {
		return catalog.Packet{}, err
	}
	p, ok := f.Packets[n]
	if !ok {
		return catalog.Packet{}, catalog.ErrPacketNotYet
	}
	return p, nil
}
