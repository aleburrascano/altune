package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/ids"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"

	shellfind "altune/api/search/internal/shell/find"
)

var FindSearchID = uuid.MustParse("5ea2c41d-0000-4000-8000-000000000001")

func FindNow() time.Time { return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC) }

func FindDeps(t memory.TB, bg *background.Tracker, catalog ports.LiveCatalog, mem shellfind.Memory, events ports.EventStore) shellfind.Deps {
	t.Helper()
	return shellfind.Deps{
		Catalog: catalog, Memory: mem, Events: events, Launcher: bg,
		IDs: ids.Source(func() uuid.UUID { return FindSearchID }), Now: FindNow,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}
