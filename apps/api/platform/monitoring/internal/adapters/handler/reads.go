package handler

import (
	"altune/api/platform/monitoring/internal/service"
)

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
