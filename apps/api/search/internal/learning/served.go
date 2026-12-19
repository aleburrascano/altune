package learning

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
)

type Acceptance interface {
	Matcher(document []byte) (matchermodel.Document, core.Matcher, error)
	Votes(document []byte) (votesmodel.Document, core.Votes, error)
}

type Served struct {
	Version core.ModelVersion
	Found   bool
	Pinned  bool
	Note    string
}

func (s Served) Embedded() bool { return !s.Found }

func ServedModel(ctx context.Context, registry ports.ModelRegistry, accept Acceptance, kind core.ModelKind) (Served, error) {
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
	versions, err := registry.Versions(ctx, kind)
	if err != nil {
		return Served{}, fmt.Errorf("read the %s models: %w", kind, err)
	}
	for _, v := range versions {
		if v.ID != live.ID && accepted(accept, kind, v.Document) == nil {
			return Served{Version: v, Found: true, Pinned: live.Pinned, Note: "the live version " + live.ID.String() + " fails the server's own acceptance, so version " + v.ID.String() + " is served"}, nil
		}
	}
	return Served{Pinned: live.Pinned, Note: "the live version " + live.ID.String() + " fails the server's own acceptance and no recent version passes, so the embedded model is served"}, nil
}

func accepted(accept Acceptance, kind core.ModelKind, document []byte) error {
	var err error
	switch kind {
	case core.ModelKindSameItem:
		_, _, err = accept.Matcher(document)
	case core.ModelKindVotes:
		_, _, err = accept.Votes(document)
	default:
		return fmt.Errorf("%w: %q", core.ErrModelKindUnknown, string(kind))
	}
	if err != nil {
		return fmt.Errorf("the %s document is refused: %w", kind, err)
	}
	return nil
}
