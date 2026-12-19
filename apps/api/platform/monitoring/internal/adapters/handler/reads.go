package handler

import (
	"altune/api/platform/monitoring/internal/core"
	"time"
)

func optionalMs(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

func sloStatusText(state core.SLOState) SLOStatusText {
	switch state {
	case core.SLOStateOK:
		return SLOStatusOK
	case core.SLOStateBurning:
		return SLOStatusBurning
	case core.SLOStatePendingEvents:
		return SLOStatusPendingEvents
	case core.SLOStateStale:
		return SLOStatusStale
	case core.SLOStateNotEvaluating:
	}
	return SLOStatusNotEvaluating
}

func projectSLOs(report core.SLOReport) slosResponse {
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
		if v, ok := core.Attainment(st.Counts); ok {
			dto.Attainment = &v
		}
		if v, ok := core.BudgetRemaining(st.Counts, st.Spec.Target); ok {
			dto.BudgetRemaining = &v
		}
		out.SLOs = append(out.SLOs, dto)
	}
	return out
}
