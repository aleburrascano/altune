package memory

import (
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/shared/background"
)

func NewOwnership(t TB, bg *background.Tracker, reader ports.OwnershipReader, filler ports.TrackNumberFiller) *service.OwnershipEnrichmentService {
	t.Helper()
	svc, err := service.NewOwnershipEnrichmentService(bg, reader, filler)
	if err != nil {
		t.Fatalf("inlibrary.NewOwnershipEnrichmentService: %v", err)
	}
	return svc
}
