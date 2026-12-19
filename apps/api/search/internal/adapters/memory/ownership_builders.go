package memory

import (
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/background"
)

func NewOwnership(t TB, bg *background.Tracker, reader ports.OwnershipReader, filler ports.TrackNumberFiller) *shell.OwnershipEnrichmentService {
	t.Helper()
	svc, err := shell.NewOwnershipEnrichmentService(bg, reader, filler)
	if err != nil {
		t.Fatalf("inlibrary.NewOwnershipEnrichmentService: %v", err)
	}
	return svc
}
