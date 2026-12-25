package catalog

import (
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

var (
	ErrDumpRequired   = errors.New("search catalog: a dump is required")
	ErrMirrorRequired = errors.New("search catalog: a mirror is required")
	ErrFeedRequired   = errors.New("search catalog: a replication feed is required")
	ErrClockRequired  = errors.New("search catalog: a clock is required")
	ErrLoggerRequired = errors.New("search catalog: a logger is required")
)

type LoaderDeps struct {
	Dump   ports.CatalogDump
	Mirror ports.CatalogMirror
	Now    clock.Func
	Logger *slog.Logger
}

type Loader struct {
	d LoaderDeps
}

func NewLoader(d LoaderDeps) (*Loader, error) {
	switch {
	case d.Dump == nil:
		return nil, ErrDumpRequired
	case d.Mirror == nil:
		return nil, ErrMirrorRequired
	case d.Now == nil:
		return nil, ErrClockRequired
	case d.Logger == nil:
		return nil, ErrLoggerRequired
	}
	return &Loader{d: d}, nil
}

var urlKindNames = map[catalog.URLKind]string{
	catalog.URLYouTubeChannel: "youtube_channel",
	catalog.URLAppleArtist:    "apple_artist",
	catalog.URLGeniusArtist:   "genius_artist",
	catalog.URLWikidataItem:   "wikidata_item",
}

var urlKinds = []catalog.URLKind{catalog.URLYouTubeChannel, catalog.URLAppleArtist, catalog.URLGeniusArtist, catalog.URLWikidataItem}

type loadCount struct {
	tables  map[string]int64
	urls    map[catalog.URLKind]int64
	skipped int64
}

func (l *Loader) Load(ctx context.Context) error {
	start := l.d.Now()
	count := loadCount{tables: map[string]int64{}, urls: map[catalog.URLKind]int64{}}
	var origin catalog.Origin
	fill := func(put func(catalog.KeptRow) error) (catalog.Origin, error) {
		var err error
		origin, err = l.d.Dump.Stream(ctx, func(name string, row catalog.Row) error {
			return count.keep(name, row, put)
		})
		return origin, err
	}
	if err := l.d.Mirror.Load(ctx, fill, start); err != nil {
		return fmt.Errorf("search catalog: load the dump: %w", err)
	}
	l.d.Logger.InfoContext(ctx, "search.catalog.loaded", count.attrs(origin, l.d.Now().Sub(start))...)
	return nil
}

func (c *loadCount) keep(name string, row catalog.Row, put func(catalog.KeptRow) error) error {
	table, ok := catalog.TableNamed(name)
	if !ok {
		return nil
	}
	kept, keep, err := catalog.Keep(table, row)
	if err != nil {
		return fmt.Errorf("table %s: %w", name, err)
	}
	if !keep {
		c.skipped++
		return nil
	}
	if text, ok := row.Value("url"); ok && table.Filter == catalog.FilterURLKind {
		c.urls[catalog.KindOfURL(text.Text)]++
	}
	c.tables[name]++
	return put(kept)
}

func (c *loadCount) attrs(origin catalog.Origin, took time.Duration) []any {
	attrs := []any{slog.Int64("schema", int64(origin.Schema)), slog.Int64("replication", int64(origin.Replication)), slog.Float64("seconds", took.Seconds())}
	for _, table := range catalog.Tables() {
		attrs = append(attrs, slog.Int64(table.Name, c.tables[table.Name]))
	}
	for _, kind := range urlKinds {
		attrs = append(attrs, slog.Int64(urlKindNames[kind], c.urls[kind]))
	}
	return append(attrs, slog.Int64("skipped_urls", c.skipped))
}
