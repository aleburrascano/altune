package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
)

var ErrSLOCountsRequired = errors.New("alerts: Sources.SLOCounts is required when SLODefinitions is set")

type featureBurn struct {
	feature      string
	defs         []domain.SLODefinition
	policy       domain.BurnPolicy
	counts       ports.SLOCountReader
	clock        clock.Func
	last         *domain.Alert
	latchedUntil time.Time
}

type burningSLO struct {
	def         domain.SLODefinition
	long, short domain.WindowCounts
}

func featureBurnConditions(defs []domain.SLODefinition, policy domain.BurnPolicy, counts ports.SLOCountReader, clk clock.Func) []domain.Condition {
	byFeature := map[string][]domain.SLODefinition{}
	for _, def := range defs {
		byFeature[def.Feature] = append(byFeature[def.Feature], def)
	}
	features := make([]string, 0, len(byFeature))
	for feature := range byFeature {
		features = append(features, feature)
	}
	slices.Sort(features)
	conditions := make([]domain.Condition, 0, len(features))
	for _, feature := range features {
		members := byFeature[feature]
		slices.SortFunc(members, func(a, b domain.SLODefinition) int { return strings.Compare(a.Name, b.Name) })
		f := &featureBurn{feature: feature, defs: members, policy: policy, counts: counts, clock: clk}
		conditions = append(conditions, domain.Condition{Key: domain.FeatureBurnKey(feature), Eval: f.eval})
	}
	return conditions
}

func (f *featureBurn) eval(ctx context.Context) *domain.Alert {
	now := f.clock().UTC()
	var burning []burningSLO
	for _, def := range f.defs {
		long, err := f.counts.SLOCounts(ctx, def.Name, now.Add(-f.policy.Long), now)
		if err != nil {
			return f.readFailed(ctx, def, err)
		}
		short, err := f.counts.SLOCounts(ctx, def.Name, now.Add(-f.policy.Short), now)
		if err != nil {
			return f.readFailed(ctx, def, err)
		}
		if f.policy.Burning(long, short, def.Target) {
			burning = append(burning, burningSLO{def: def, long: long, short: short})
		}
	}
	if len(burning) > 0 {
		f.last = f.alert(burning)
		f.latchedUntil = now.Add(f.policy.Latch())
		return f.last
	}
	if now.Before(f.latchedUntil) {
		return f.last
	}
	f.last = nil
	return nil
}

func (f *featureBurn) readFailed(ctx context.Context, def domain.SLODefinition, err error) *domain.Alert {
	slog.WarnContext(ctx, "slo burn read failed", "key", domain.FeatureBurnKey(f.feature), "slo", def.Name, logging.KeyError, err)
	return f.last
}

func (f *featureBurn) alert(burning []burningSLO) *domain.Alert {
	parts := make([]string, 0, len(burning))
	for _, b := range burning {
		parts = append(parts, fmt.Sprintf("%s (%s) is burning its %d-day error budget at %.1fx over %s (%d of %d bad) and %.1fx over %s (%d of %d bad); "+
			"the page threshold is %.1fx for a %.1f%% target",
			b.def.Title, b.def.Name, domain.SLOWindowDays,
			domain.BurnRate(b.long, b.def.Target), f.policy.Long, b.long.Bad(), b.long.Total,
			domain.BurnRate(b.short, b.def.Target), f.policy.Short, b.short.Bad(), b.short.Total,
			f.policy.EffectiveThreshold(b.def.Target), b.def.Target*100))
	}
	return &domain.Alert{
		Title:    fmt.Sprintf("altune error budget burning fast: %s", f.feature),
		Message:  strings.Join(parts, "; "),
		Severity: domain.SeverityWatch,
	}
}
