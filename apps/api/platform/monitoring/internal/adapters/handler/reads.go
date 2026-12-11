package handler

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"time"
)

func optionalMs(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

func sloStatusText(state domain.SLOState) SLOStatusText {
	switch state {
	case domain.SLOStateOK:
		return SLOStatusOK
	case domain.SLOStateBurning:
		return SLOStatusBurning
	case domain.SLOStatePendingEvents:
		return SLOStatusPendingEvents
	case domain.SLOStateStale:
		return SLOStatusStale
	case domain.SLOStateNotEvaluating:
	}
	return SLOStatusNotEvaluating
}

func projectSLOs(report domain.SLOReport) slosResponse {
	out := slosResponse{
		Evaluating: report.Evaluating, LiveIntervalSecs: int64(report.LiveInterval / time.Second),
		LiveCadenceLowered: report.LiveCadenceLowered, SlowestQuery: string(report.SlowestQuery),
		SlowestQueryMs: report.SlowestQueryTook.Milliseconds(),
		LastLiveMs:     optionalMs(report.LastLiveAt), LastRollupMs: optionalMs(report.LastRollupAt),
		SLOs: make([]sloStatusDTO, 0, len(report.Statuses)),
	}
	for _, st := range report.Statuses {
		dto := sloStatusDTO{
			Name: st.Spec.Name, Feature: st.Spec.Feature, Tier: SLOTier(st.Spec.Tier), Target: st.Spec.Target,
			WindowDays: st.Spec.WindowDays, Good: st.Counts.Good, Total: st.Counts.Total,
			Burn1h: st.Burn1h, Burn24h: st.Burn24h, Status: sloStatusText(st.State), EvaluatedAtMs: optionalMs(st.EvaluatedAt),
		}
		if v, ok := domain.Attainment(st.Counts); ok {
			dto.Attainment = &v
		}
		if v, ok := domain.BudgetRemaining(st.Counts, st.Spec.Target); ok {
			dto.BudgetRemaining = &v
		}
		out.SLOs = append(out.SLOs, dto)
	}
	return out
}

func projectEvalStatus(st service.MeterStatus) evalStatusDTO {
	out := evalStatusDTO{
		Enabled: st.Enabled, Paused: st.Paused, State: st.State,
		Score: st.Score, Baseline: st.Baseline, Errored: st.Errored,
		LastRun: st.LastRun, Error: st.Error,
	}
	for _, q := range st.Queries {
		out.Queries = append(out.Queries, evalQueryDTO{Query: q.Query, Expect: q.Expect, Passed: q.Passed, Position: q.Position})
	}
	return out
}
