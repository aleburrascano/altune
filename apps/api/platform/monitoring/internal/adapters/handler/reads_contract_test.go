package handler_test

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/ports"
	"testing"
)

func TestContract_AcquisitionMatchesFixture(t *testing.T) {
	reader := fakeAcquisitionReader{status: ports.DownloadStatusReport{
		InFlight: 1, Succeeded: 2, Failed: 3, Rejected: 4, QueueDepth: 5, QueueCapacity: 6,
	}}
	rec := serveRead(t, handler.Deps{Acquisition: reader}, "/acquisition")
	assertMatchesFixture(t, "observe_acquisition.json", rec.Body.Bytes())
}
