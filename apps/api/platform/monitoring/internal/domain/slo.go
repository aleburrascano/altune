package domain

import "time"

const (
	SLOTierHeadline = "headline"
	SLOShapeRoute   = "route"
)

const RouteGoodColumn = "good_0"

type RouteFilter struct {
	Route           string
	NotStatus       int
	NotRejectReason string
}

func IsRoute(s SLOSpec) bool {
	return s.Shape == SLOShapeRoute
}

func RouteFilterOf(s SLOSpec) RouteFilter {
	return RouteFilter{Route: s.Route, NotStatus: s.RouteNotStatus, NotRejectReason: s.RouteNotRejectReason}
}

func RouteQueryID(s SLOSpec) SLOQueryID {
	return SLOQueryID("route/" + s.Name)
}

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
