package providers

import (
	"altune/api/search/internal/core"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

var defaultKindOrder = []core.ResultKind{
	core.ResultKindArtist,
	core.ResultKindTrack,
	core.ResultKindAlbum,
}

func SearchAcrossKinds(
	ctx context.Context,
	provider, query string,
	requested, supported map[core.ResultKind]bool,
	searchOne func(ctx context.Context, kind core.ResultKind) ([]core.SearchResult, error),
) ([]core.SearchResult, error) {
	var run kindsRun
	for _, kind := range defaultKindOrder {
		if requested[kind] && supported[kind] {
			items, err := searchOne(ctx, kind)
			run.record(ctx, provider, query, kind, items, err)
		}
	}
	return run.results, KindsOutcome(provider, run.attempted, run.failed, run.errs)
}

type kindsRun struct {
	results   []core.SearchResult
	attempted int
	failed    []core.ResultKind
	errs      []error
}

func (k *kindsRun) record(
	ctx context.Context,
	provider, query string,
	kind core.ResultKind,
	items []core.SearchResult,
	err error,
) {
	k.attempted++
	if err != nil {
		slog.WarnContext(ctx, provider+".search_kind_failed",
			"kind", kind.String(), logging.SearchTextAttr(query),
			logging.KeyError, redact.Secrets(logging.ScrubSearchErr(err, query)))
		k.failed = append(k.failed, kind)
		k.errs = append(k.errs, err)
		return
	}
	k.results = append(k.results, items...)
}

func KindsOutcome(provider string, attempted int, failed []core.ResultKind, errs []error) error {
	switch {
	case len(failed) == 0:
		return nil
	case len(failed) == attempted:
		return fmt.Errorf("%s: all %d kind searches failed: %w", provider, attempted, errs[len(errs)-1])
	default:
		return &core.PartialKindsError{Failed: failed, Err: errors.Join(errs...)}
	}
}

func AllSearchKinds() core.ResultKindSet {
	return core.AllKinds()
}
