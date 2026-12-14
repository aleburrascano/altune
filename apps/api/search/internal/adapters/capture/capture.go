package capture

import (
	"altune/api/search/internal/domain"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

var (
	errNoTaps  = errors.New("search-replay: the input holds no taps")
	errNoPages = errors.New("discography-replay: the input holds no pages")
)

type Tap struct {
	SearchID  string `json:"search_id"`
	QueryNorm string `json:"query_norm"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	Signature string `json:"result_signature"`
	Position  int    `json:"position"`

	TappedAt time.Time `json:"tapped_at,omitzero"`
}

type Fact struct {
	ISRC  string   `json:"isrc,omitempty"`
	ISRCs []string `json:"isrcs,omitempty"`
	UPC   string   `json:"upc,omitempty"`
}

func (f Fact) Empty() bool { return f.ISRC == "" && len(f.ISRCs) == 0 && f.UPC == "" }

type Record struct {
	Tap
	Providers [][]domain.SearchResult `json:"providers"`
	Facts     map[string]Fact         `json:"facts,omitempty"`
	Relevance domain.Relevance        `json:"relevance,omitempty"`
}

func (r *Record) Validate() error {
	if r.QueryNorm == "" || r.Signature == "" {
		return errors.New("not a search record: it has no query or result signature")
	}
	return nil
}

type Listing struct {
	Provider string                `json:"provider"`
	Releases []domain.SearchResult `json:"releases"`
}

type Page struct {
	Seed     string    `json:"seed"`
	Partial  bool      `json:"partial,omitempty"`
	Listings []Listing `json:"listings"`

	Facts map[string]Fact `json:"facts,omitempty"`
}

func (p *Page) Validate() error {
	if p.Seed == "" {
		return errors.New("not an artist page: it has no seed")
	}
	seedProvider, _, _ := strings.Cut(strings.Fields(p.Seed)[0], ":")
	for _, l := range p.Listings {
		if l.Provider == seedProvider && len(l.Releases) > 0 {
			return nil
		}
	}
	return fmt.Errorf("the %s listing of the seed holds no releases, so the provider failed or refused: the page would corrupt the score", seedProvider)
}

func ReadTaps(in io.Reader) ([]Tap, error) { return readCapture[Tap](in, errNoTaps, "search-replay") }

func ReadRecords(in io.Reader) ([]Record, error) {
	return readCapture[Record](in, errNoTaps, "search-replay")
}

func ReadPages(in io.Reader) ([]Page, error) {
	return readCapture[Page](in, errNoPages, "discography-replay")
}

func readCapture[T any](in io.Reader, empty error, label string) ([]T, error) {
	out, err := read[T](in)
	if errors.Is(err, errEmpty) {
		return nil, empty
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", label, err)
	}
	return out, nil
}
