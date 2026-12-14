package commands

import (
	"altune/api/search"
	"altune/api/shared/config"
	"context"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

const searchModelsTimeout = 30 * time.Second

var (
	errPointNeedsKind   = errors.New("search-models: -point needs -kind, so the move is named in full")
	errPointNeedsReason = errors.New("search-models: -point needs -reason, which is kept with the move")
	errUnpinNeedsReason = errors.New("search-models: -unpin needs -kind and -reason and no -point")
	errKindWithoutPoint = errors.New("search-models: -reason and -kind with a version id go with -point")
)

type SearchModelsRequest struct {
	Kind   string
	Point  int64
	Reason string
	Limit  int
	Unpin  bool
}

var liveMarkers = map[bool]string{true: "live"}

var pinMarkers = map[bool]string{true: "pinned"}

var listedKinds = []search.ModelKind{search.ModelKindSameItem, search.ModelKindVotes}

func RunSearchModels(cfg *config.Config, req SearchModelsRequest, out io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), searchModelsTimeout)
	defer cancel()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("search-models: %w", err)
	}
	defer pool.Close()
	return RunSearchModelsOn(ctx, search.NewModelRegistry(pool), req, out)
}

func RunSearchModelsOn(ctx context.Context, registry search.ModelRegistry, req SearchModelsRequest, out io.Writer) error {
	if req.Unpin {
		return unpinModel(ctx, registry, req, out)
	}
	if req.Point == 0 && req.Reason != "" {
		return errKindWithoutPoint
	}
	if req.Point != 0 {
		return pointModel(ctx, registry, req, out)
	}
	kinds, err := kindsOf(req.Kind)
	if err != nil {
		return err
	}
	for _, kind := range kinds {
		if err := listModels(ctx, registry, kind, req.Limit, out); err != nil {
			return err
		}
	}
	return nil
}

func kindsOf(raw string) ([]search.ModelKind, error) {
	if raw == "" {
		return listedKinds, nil
	}
	kind, err := search.ParseModelKind(raw)
	if err != nil {
		return nil, fmt.Errorf("search-models: -kind: %w", err)
	}
	return []search.ModelKind{kind}, nil
}

func listModels(ctx context.Context, registry search.ModelRegistry, kind search.ModelKind, limit int, out io.Writer) error {
	versions, err := registry.List(ctx, kind, limit)
	if err != nil {
		return fmt.Errorf("search-models: %w", err)
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(w, "%s\t\t\t\t\n", kind)
	_, _ = fmt.Fprintln(w, "id\tcreated_at\tcreated_by\tlive\tpin\tgate summary")
	for _, v := range versions {
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", v.ID, v.CreatedAt.UTC().Format(time.RFC3339), v.CreatedBy, liveMarkers[v.Live], pinMarkers[v.Pinned], v.Reason)
	}
	if len(versions) == 0 {
		_, _ = fmt.Fprintln(w, "(no version published: the embedded model is served)")
	}
	_, _ = fmt.Fprintln(w)
	if err := w.Flush(); err != nil {
		return fmt.Errorf("search-models: write the listing: %w", err)
	}
	return nil
}

func pointModel(ctx context.Context, registry search.ModelRegistry, req SearchModelsRequest, out io.Writer) error {
	if req.Kind == "" {
		return errPointNeedsKind
	}
	if req.Reason == "" {
		return errPointNeedsReason
	}
	kind, err := search.ParseModelKind(req.Kind)
	if err != nil {
		return fmt.Errorf("search-models: -kind: %w", err)
	}
	id := search.ModelID(req.Point)
	if err := registry.Point(ctx, kind, id, req.Reason); err != nil {
		return fmt.Errorf("search-models: %w", err)
	}
	_, _ = fmt.Fprintf(out, "%s now points at version %s and is pinned, so the refit leaves it alone until `api search-models -unpin`; every instance serves it within DISCOVERY_MODEL_RELOAD_INTERVAL\n", kind, id)
	return nil
}

func unpinModel(ctx context.Context, registry search.ModelRegistry, req SearchModelsRequest, out io.Writer) error {
	if req.Kind == "" {
		return errPointNeedsKind
	}
	if req.Reason == "" || req.Point != 0 {
		return errUnpinNeedsReason
	}
	kind, err := search.ParseModelKind(req.Kind)
	if err != nil {
		return fmt.Errorf("search-models: -kind: %w", err)
	}
	if err := registry.Unpin(ctx, kind, req.Reason); err != nil {
		return fmt.Errorf("search-models: %w", err)
	}
	_, _ = fmt.Fprintf(out, "%s is unpinned: the next refit may publish a new version\n", kind)
	return nil
}
