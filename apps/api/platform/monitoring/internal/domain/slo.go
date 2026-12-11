package domain

import "time"

const (
	SLOTierHeadline = "headline"
	SLOShapeRoute   = "route"
)

func FeatureBurnKey(feature string) string {
	return "slo_burn." + feature
}

func IsHeadline(s SLOSpec) bool {
	return s.Tier == SLOTierHeadline
}

func HasPendingEvents(s SLOSpec) bool {
	return len(s.Pending) > 0
}

func IsEvaluable(s SLOSpec) bool {
	return s.Shape != SLOShapeRoute && s.Query != "" && s.Column != "" && !HasPendingEvents(s)
}

func JudgeLag(q SLOQuery) time.Duration {
	return time.Duration(q.GraceMillis) * time.Millisecond
}
