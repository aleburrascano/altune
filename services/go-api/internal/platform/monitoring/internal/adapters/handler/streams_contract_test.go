package handler_test

import (
	"altune/go-api/internal/shared/events"
	"altune/go-api/internal/shared/events/eventstest"
	"altune/go-api/internal/shared/ids"
	"log/slog"
	"net/http/httptest"
	"testing"
)

func TestContract_EventFrameMatchesFixture(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/events/stream")

	marker := "contract-" + ids.Real().String()
	fx.tap.Publish(withCorrelation(t, "contract-corr"), ids.NewUserId(ids.Real()), eventstest.Fielded(events.EventType(marker), map[string]any{"track_id": "trk-1"}))

	assertMatchesFixture(t, "observe_events_frame.json", []byte(conn.awaitData(t, marker)))
}

func TestContract_LogFrameMatchesFixture(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/logs/stream")

	marker := "contract-" + ids.Real().String()
	slog.InfoContext(withCorrelation(t, "contract-corr"), marker, slog.String("stage", "resolve"))

	assertMatchesFixture(t, "observe_logs_frame.json", []byte(conn.awaitData(t, marker)))
}
