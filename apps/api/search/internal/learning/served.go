package learning

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
)

const fallbackScan = 10

type Acceptance interface {
	Matcher(document []byte) (matchermodel.Document, domain.Matcher, error)
	Votes(document []byte) (votesmodel.Document, domain.Votes, error)
}

type Served struct {
	Version domain.ModelVersion
	Found   bool
	Pinned  bool
	Note    string
}

func (s Served) Embedded() bool { return !s.Found }

func ServedModel(ctx context.Context, registry ports.ModelRegistry, accept Acceptance, kind domain.ModelKind) (Served, error) {
	live, found, err := registry.Live(ctx, kind)
	if err != nil {
		return Served{}, fmt.Errorf("read the live %s model: %w", kind, err)
	}
	if !found {
		return Served{Note: "the registry has no live pointer"}, nil
	}
	if accepted(accept, kind, live.Document) == nil {
		return Served{Version: live, Found: true, Pinned: live.Pinned}, nil
	}
	recent, err := registry.Recent(ctx, kind, fallbackScan)
	if err != nil {
		return Served{}, fmt.Errorf("read the recent %s models: %w", kind, err)
	}
	for _, v := range recent {
		if v.ID != live.ID && accepted(accept, kind, v.Document) == nil {
			return Served{Version: v, Found: true, Pinned: live.Pinned, Note: "the live version " + live.ID.String() + " fails the server's own acceptance, so version " + v.ID.String() + " is served"}, nil
		}
	}
	return Served{Pinned: live.Pinned, Note: "the live version " + live.ID.String() + " fails the server's own acceptance and no recent version passes, so the embedded model is served"}, nil
}

func accepted(accept Acceptance, kind domain.ModelKind, document []byte) error {
	var err error
	switch kind {
	case domain.ModelKindSameItem:
		_, _, err = accept.Matcher(document)
	case domain.ModelKindVotes:
		_, _, err = accept.Votes(document)
	default:
		return fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if err != nil {
		return fmt.Errorf("the %s document is refused: %w", kind, err)
	}
	return nil
}
