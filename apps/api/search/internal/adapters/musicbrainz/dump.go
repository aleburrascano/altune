package musicbrainz

import (
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"net/http"
)

var (
	_ ports.CatalogDump = (*Dump)(nil)

	ErrDumpClientRequired = errors.New("musicbrainz dump: an HTTP client is required")
	ErrDumpBaseRequired   = errors.New("musicbrainz dump: the base address of the full exports is required")
	ErrDumpBadLine        = errors.New("musicbrainz dump: a line has the wrong number of columns")
	ErrDumpIncomplete     = errors.New("musicbrainz dump: an archive lacks its sequence numbers")
)

const DumpBase = "https://data.metabrainz.org/pub/musicbrainz/data/fullexport/"

type Dump struct {
	client *http.Client
	base   string
}

func NewDump(client *http.Client, base string) (*Dump, error) {
	return &Dump{client: client, base: base}, nil
}

func (d *Dump) Stream(ctx context.Context, visit func(table string, row catalog.Row) error) (catalog.Origin, error) {
	return catalog.Origin{}, nil
}
