package domain

type SLOQueryID string

type SLOSpec struct {
	Name                 string
	Feature              string
	Tier                 string
	Shape                string
	Target               float64
	WindowDays           int
	Policy               string
	Events               []string
	Pending              []string
	Route                string
	RouteNotStatus       int
	RouteNotRejectReason string
	Query                SLOQueryID
	Column               string
}

type SLOQuery struct {
	ID          SLOQueryID
	SQL         string
	GraceMillis int
}

type SLOAlertSpec struct {
	Name         string
	Threshold    float64
	LongSeconds  int
	ShortSeconds int
	MinTotal     int
	MinBad       int
}

func SLOSpecs() []SLOSpec {
	return []SLOSpec{
		{Name: "play-download-fast", Feature: "play", Tier: "aspirational", Shape: "timed", Target: 0.9, WindowDays: 28, Policy: "", Events: []string{"download_queued", "download_done"}, Pending: []string{"download_queued", "download_done"}, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q003", Column: "good_0"},
		{Name: "play-ready-cache", Feature: "play", Tier: "diagnostic", Shape: "timed", Target: 0.9, WindowDays: 28, Policy: "", Events: []string{"play_requested", "audio_audible"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q005", Column: "good_0"},
		{Name: "play-start-answered", Feature: "play", Tier: "diagnostic", Shape: "timed", Target: 0.99, WindowDays: 28, Policy: "", Events: []string{"play_requested", "audio_audible"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q006", Column: "good_0"},
		{Name: "play-start-fast", Feature: "play", Tier: "headline", Shape: "timed", Target: 0.95, WindowDays: 28, Policy: "default", Events: []string{"play_requested", "audio_audible"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q006", Column: "good_1"},
		{Name: "play-start-tail", Feature: "play", Tier: "diagnostic", Shape: "timed", Target: 0.99, WindowDays: 28, Policy: "", Events: []string{"play_requested", "audio_audible"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q006", Column: "good_2"},
		{Name: "search-page-fast", Feature: "search", Tier: "diagnostic", Shape: "timed", Target: 0.9, WindowDays: 28, Policy: "", Events: []string{"page_scrolled", "page_shown"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q004", Column: "good_0"},
		{Name: "search-pick-first", Feature: "search", Tier: "diagnostic", Shape: "verdict", Target: 0.8, WindowDays: 28, Policy: "", Events: []string{"pick_made", "search_left"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q008", Column: "good_0"},
		{Name: "search-results-few", Feature: "search", Tier: "diagnostic", Shape: "instance", Target: 0.8, WindowDays: 7, Policy: "", Events: []string{"results_shown"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q001", Column: "good_0"},
		{Name: "search-results-ok", Feature: "search", Tier: "headline", Shape: "instance", Target: 0.99, WindowDays: 28, Policy: "default", Events: []string{"results_shown"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q001", Column: "good_1"},
		{Name: "search-results-quirk", Feature: "search", Tier: "diagnostic", Shape: "instance", Target: 0.5, WindowDays: 28, Policy: "", Events: []string{"results_shown"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q001", Column: "good_2"},
		{Name: "search-route-token", Feature: "search", Tier: "diagnostic", Shape: "route", Target: 0.99, WindowDays: 28, Policy: "", Events: nil, Pending: nil, Route: "POST /auth/v1/token", RouteNotStatus: 429, RouteNotRejectReason: "", Query: "", Column: ""},
		{Name: "search-suggest-fast", Feature: "search", Tier: "diagnostic", Shape: "timed", Target: 0.9, WindowDays: 28, Policy: "", Events: []string{"suggest_requested", "suggest_shown"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q007", Column: "good_0"},
		{Name: "search-suggest-instant", Feature: "search", Tier: "diagnostic", Shape: "instance", Target: 0.9, WindowDays: 28, Policy: "", Events: []string{"suggest_shown"}, Pending: nil, Route: "", RouteNotStatus: 0, RouteNotRejectReason: "", Query: "q002", Column: "good_0"},
	}
}

func SLOQueries() []SLOQuery {
	return []SLOQuery{
		{ID: "q001", SQL: "SELECT COALESCE(e.platform, '') AS platform, COALESCE(e.app_version, '') AS app_version, count(*) FILTER (WHERE TRUE) AS total, count(*) FILTER (WHERE TRUE AND ((e.payload->>'count')::bigint BETWEEN 1 AND 5) AND ((e.payload->>'count')::bigint <= 4)) AS good_0, count(*) FILTER (WHERE TRUE AND (e.payload->>'outcome' <> 'error')) AS good_1, count(*) FILTER (WHERE TRUE AND (e.payload->>'outcome' = 'o''k') AND ((e.payload->>'failed')::boolean = false)) AS good_2 FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) e WHERE e.event_type = 'results_shown' AND NOT e.synced_from_prod AND e.occurred_at >= $1::timestamptz AND e.occurred_at < $2::timestamptz GROUP BY 1, 2", GraceMillis: 0},
		{ID: "q002", SQL: "SELECT COALESCE(e.platform, '') AS platform, COALESCE(e.app_version, '') AS app_version, count(*) FILTER (WHERE TRUE) AS total, count(*) FILTER (WHERE TRUE AND ((e.payload->>'elapsed_ms')::bigint <= 300)) AS good_0 FROM search_events e WHERE e.event_type = 'suggest_shown' AND NOT e.synced_from_prod AND e.occurred_at >= $1::timestamptz AND e.occurred_at < $2::timestamptz GROUP BY 1, 2", GraceMillis: 0},
		{ID: "q003", SQL: "SELECT COALESCE(s.platform, '') AS platform, COALESCE(s.app_version, '') AS app_version, count(*) FILTER (WHERE (e.payload IS NOT NULL OR s.occurred_at < $2::timestamptz - interval '90000 milliseconds') AND TRUE AND (e.payload IS NULL OR TRUE)) AS total, count(*) FILTER (WHERE e.payload IS NOT NULL AND TRUE AND ((e.payload->>'elapsed_ms')::bigint <= 60000)) AS good_0 FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) s LEFT JOIN LATERAL (SELECT x.payload FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) x WHERE (s.user_id IS NULL OR x.user_id IS NULL OR x.user_id = s.user_id) AND x.correlation_id = s.correlation_id AND x.event_type = 'download_done' AND NOT x.synced_from_prod ORDER BY x.occurred_at, x.id LIMIT 1) e ON TRUE WHERE s.event_type = 'download_queued' AND NOT s.synced_from_prod AND s.correlation_id IS NOT NULL AND s.occurred_at >= $1::timestamptz AND s.occurred_at < $2::timestamptz GROUP BY 1, 2", GraceMillis: 90000},
		{ID: "q004", SQL: "SELECT COALESCE(s.platform, '') AS platform, COALESCE(s.app_version, '') AS app_version, count(*) FILTER (WHERE (e.payload IS NOT NULL OR s.occurred_at < $2::timestamptz - interval '30800 milliseconds') AND TRUE AND (e.payload IS NULL OR TRUE)) AS total, count(*) FILTER (WHERE e.payload IS NOT NULL AND TRUE AND ((e.payload->>'elapsed_ms')::bigint <= 800)) AS good_0 FROM search_events s LEFT JOIN LATERAL (SELECT x.payload FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) x WHERE (x.user_id IS NULL OR x.user_id = s.user_id) AND x.correlation_id = s.correlation_id AND x.event_type = 'page_shown' AND NOT x.synced_from_prod ORDER BY x.occurred_at, x.id LIMIT 1) e ON TRUE WHERE s.event_type = 'page_scrolled' AND NOT s.synced_from_prod AND s.correlation_id IS NOT NULL AND s.occurred_at >= $1::timestamptz AND s.occurred_at < $2::timestamptz GROUP BY 1, 2", GraceMillis: 30800},
		{ID: "q005", SQL: "SELECT COALESCE(s.platform, '') AS platform, COALESCE(s.app_version, '') AS app_version, count(*) FILTER (WHERE (e.payload IS NOT NULL OR s.occurred_at < $2::timestamptz - interval '30000 milliseconds') AND ((s.payload->>'offline')::boolean = false) AND (e.payload IS NULL OR ((e.payload->>'ready')::boolean = true))) AS total, count(*) FILTER (WHERE e.payload IS NOT NULL AND ((e.payload->>'ready')::boolean = true) AND ((s.payload->>'offline')::boolean = false) AND (e.payload->>'source' = 'cache') AND (e.payload->>'source' <> 'network')) AS good_0 FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) s LEFT JOIN LATERAL (SELECT x.payload FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) x WHERE (s.user_id IS NULL OR x.user_id IS NULL OR x.user_id = s.user_id) AND x.correlation_id = s.correlation_id AND x.event_type = 'audio_audible' AND NOT x.synced_from_prod ORDER BY x.occurred_at, x.id LIMIT 1) e ON TRUE WHERE s.event_type = 'play_requested' AND NOT s.synced_from_prod AND s.correlation_id IS NOT NULL AND s.occurred_at >= $1::timestamptz AND s.occurred_at < $2::timestamptz GROUP BY 1, 2", GraceMillis: 30000},
		{ID: "q006", SQL: "SELECT COALESCE(s.platform, '') AS platform, COALESCE(s.app_version, '') AS app_version, count(*) FILTER (WHERE (e.payload IS NOT NULL OR s.occurred_at < $2::timestamptz - interval '35000 milliseconds') AND TRUE AND (e.payload IS NULL OR TRUE)) AS total, count(*) FILTER (WHERE e.payload IS NOT NULL AND TRUE AND TRUE) AS good_0, count(*) FILTER (WHERE e.payload IS NOT NULL AND TRUE AND ((e.payload->>'elapsed_ms')::bigint <= 1000)) AS good_1, count(*) FILTER (WHERE e.payload IS NOT NULL AND TRUE AND ((e.payload->>'elapsed_ms')::bigint <= 5000) AND (e.payload->>'source' = 'network')) AS good_2 FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) s LEFT JOIN LATERAL (SELECT x.payload FROM (SELECT id, user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, event_type, event_id, correlation_id, payload, occurred_at, platform, app_version, false AS synced_from_prod FROM open_client_events) x WHERE (s.user_id IS NULL OR x.user_id IS NULL OR x.user_id = s.user_id) AND x.correlation_id = s.correlation_id AND x.event_type = 'audio_audible' AND NOT x.synced_from_prod ORDER BY x.occurred_at, x.id LIMIT 1) e ON TRUE WHERE s.event_type = 'play_requested' AND NOT s.synced_from_prod AND s.correlation_id IS NOT NULL AND s.occurred_at >= $1::timestamptz AND s.occurred_at < $2::timestamptz GROUP BY 1, 2", GraceMillis: 35000},
		{ID: "q007", SQL: "SELECT COALESCE(s.platform, '') AS platform, COALESCE(s.app_version, '') AS app_version, count(*) FILTER (WHERE (e.payload IS NOT NULL OR s.occurred_at < $2::timestamptz - interval '30500 milliseconds') AND TRUE AND (e.payload IS NULL OR TRUE)) AS total, count(*) FILTER (WHERE e.payload IS NOT NULL AND TRUE AND ((e.payload->>'elapsed_ms')::bigint <= 500)) AS good_0 FROM search_events s LEFT JOIN LATERAL (SELECT x.payload FROM search_events x WHERE x.user_id = s.user_id AND x.correlation_id = s.correlation_id AND x.event_type = 'suggest_shown' AND NOT x.synced_from_prod ORDER BY x.occurred_at, x.id LIMIT 1) e ON TRUE WHERE s.event_type = 'suggest_requested' AND NOT s.synced_from_prod AND s.correlation_id IS NOT NULL AND s.occurred_at >= $1::timestamptz AND s.occurred_at < $2::timestamptz GROUP BY 1, 2", GraceMillis: 30500},
		{ID: "q008", SQL: "SELECT COALESCE(e.platform, '') AS platform, COALESCE(e.app_version, '') AS app_version, count(*) AS total, count(*) FILTER (WHERE e.event_type = 'pick_made' AND ((e.payload->>'position')::bigint <= 0)) AS good_0 FROM (SELECT DISTINCT ON (e.user_id, e.search_id) e.event_type, e.payload, e.platform, e.app_version FROM search_events e WHERE e.search_id IS NOT NULL AND NOT e.synced_from_prod AND e.occurred_at >= $1::timestamptz AND e.occurred_at < $2::timestamptz AND ((e.event_type = 'pick_made' AND TRUE) OR (e.event_type = 'search_left' AND ((e.payload->>'no_pick')::boolean = true) AND ((e.payload->>'refined_ms')::bigint >= 0))) AND NOT EXISTS (SELECT 1 FROM search_events p WHERE p.search_id = e.search_id AND p.user_id = e.user_id AND NOT p.synced_from_prod AND p.occurred_at < $1::timestamptz AND ((p.event_type = 'pick_made' AND TRUE) OR (p.event_type = 'search_left' AND ((p.payload->>'no_pick')::boolean = true) AND ((p.payload->>'refined_ms')::bigint >= 0)))) ORDER BY e.user_id, e.search_id, (e.event_type = 'pick_made') DESC, e.occurred_at, e.id) e GROUP BY 1, 2", GraceMillis: 0},
	}
}

func SLOAlerts() []SLOAlertSpec {
	return []SLOAlertSpec{
		{Name: "default", Threshold: 14.4, LongSeconds: 3600, ShortSeconds: 300, MinTotal: 20, MinBad: 3},
	}
}
