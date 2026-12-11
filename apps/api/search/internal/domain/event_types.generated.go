package domain

var clientEventNames = map[string]bool{
	"client_error":         true,
	"completed":            true,
	"download_failed":      true,
	"download_ui":          true,
	"failure_shown":        true,
	"library_add":          true,
	"outbox_flush_failed":  true,
	"play":                 true,
	"play_start":           true,
	"playback_health":      true,
	"result_clicked":       true,
	"results_shown":        true,
	"screen_view":          true,
	"search_degraded":      true,
	"search_detail_health": true,
	"search_failed":        true,
	"skip":                 true,
	"sse_reconnect":        true,
	"user_action":          true,
	"wrong_album":          true,
}

var legacyEventNames = map[string]string{
	"acquisition_ui": "download_ui",
	"detail_health":  "search_detail_health",
}

var eventNamesRequiringID = map[string]bool{
	"client_error": true,
	"download_ui":  true,
	"library_add":  true,
	"wrong_album":  true,
}
