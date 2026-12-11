package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
)

type featureBurn struct {
	feature      string
	members      []sloMember
	windows      ports.SLOBurnReader
	clock        clock.Func
	last         *domain.Alert
	latchedUntil time.Time
}

type burningSLO struct {
	member      sloMember
	long, short domain.WindowCounts
}

func featureBurnConditions(members []sloMember, windows ports.SLOBurnReader, clk clock.Func) []domain.Condition {
	byFeature := map[string][]sloMember{}
	for _, m := range members {
		byFeature[m.spec.Feature] = append(byFeature[m.spec.Feature], m)
	}
	features := make([]string, 0, len(byFeature))
	for feature := range byFeature {
		features = append(features, feature)
	}
	slices.Sort(features)
	conditions := make([]domain.Condition, 0, len(features))
	for _, feature := range features {
		group := byFeature[feature]
		slices.SortFunc(group, func(a, b sloMember) int { return strings.Compare(a.spec.Name, b.spec.Name) })
		f := &featureBurn{feature: feature, members: group, windows: windows, clock: clk}
		conditions = append(conditions, domain.Condition{Key: domain.FeatureBurnKey(feature), Eval: f.eval})
	}
	return conditions
}

func (f *featureBurn) eval(ctx context.Context) *domain.Alert {
	now := f.clock().UTC()
	var burning []burningSLO
	var unread []string
	var latch time.Duration
	for _, m := range f.members {
		long, short, err := f.windows.BurnWindows(m.spec.Name)
		if err != nil {
			slog.WarnContext(ctx, "slo burn read failed", "key", domain.FeatureBurnKey(f.feature), "slo", m.spec.Name, logging.KeyError, err)
			unread = append(unread, m.spec.Name)
			continue
		}
		if m.policy.Burning(long, short, m.spec.Target) {
			burning = append(burning, burningSLO{member: m, long: long, short: short})
			latch = max(latch, m.policy.Latch())
		}
	}
	if len(burning) > 0 {
		f.last = f.alert(burning, unread)
		f.latchedUntil = now.Add(latch)
		return f.last
	}
	if len(unread) > 0 || now.Before(f.latchedUntil) {
		return f.last
	}
	f.last = nil
	return nil
}

func windowWords(d time.Duration) string {
	if d%time.Hour == 0 {
		return fmt.Sprintf("%d h", d/time.Hour)
	}
	return fmt.Sprintf("%d min", d/time.Minute)
}

func (f *featureBurn) alert(burning []burningSLO, unread []string) *domain.Alert {
	var parts []string
	for _, b := range burning {
		spec, policy := b.member.spec, b.member.policy
		parts = append(parts, fmt.Sprintf("%s is failing too often and is using up its %d-day error budget fast. "+
			"Over the last %s, %d of %d were bad (%.1fx the allowed rate); over the last %s, %d of %d were bad (%.1fx). "+
			"The page threshold is %.1fx for a %.2f%% target. "+
			"What to do: open /observe/slos for the 28-day budget, then check recent releases and logs for the %s feature.",
			spec.Name, spec.WindowDays,
			windowWords(policy.Long), b.long.Bad(), b.long.Total, domain.BurnRate(b.long, spec.Target),
			windowWords(policy.Short), b.short.Bad(), b.short.Total, domain.BurnRate(b.short, spec.Target),
			policy.EffectiveThreshold(spec.Target), spec.Target*100, f.feature))
	}
	if len(unread) > 0 {
		parts = append(parts, "Could not read: "+strings.Join(unread, ", ")+".")
	}
	return &domain.Alert{
		Title:    fmt.Sprintf("altune error budget burning fast: %s", f.feature),
		Message:  strings.Join(parts, "\n"),
		Severity: domain.SeverityWatch,
	}
}
