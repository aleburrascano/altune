package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"context"
)

type UnreleasedPart func(*shell.Wiring)

func UnreleasedWiring(t memory.TB, cache ports.UnreleasedCache, parts ...UnreleasedPart) shell.Wiring {
	t.Helper()
	storage, err := shell.NewCachedStorage(cache)
	if err != nil {
		panic(err)
	}
	w := shell.Wiring{
		Trackers: shell.NoTrackers{},
		Storage:  storage,
		Backend:  shell.NoBackground{},
		Shutdown: t.Context().Done(),
		Jobs:     memory.NewTracker(t),
		Timer:    clock.NewTimer,
		Now:      clock.Now,
	}
	for _, part := range parts {
		part(&w)
	}
	return w
}

func UnreleasedStored(store ports.UnreleasedStore) UnreleasedPart {
	return func(w *shell.Wiring) {
		storage, err := shell.NewStoredStorage(store)
		if err != nil {
			panic(err)
		}
		w.Storage = storage
		w.Backend = storage
	}
}

func UnreleasedLifecycle(ctx context.Context, jobs *background.Tracker) UnreleasedPart {
	return func(w *shell.Wiring) { w.Shutdown, w.Jobs = ctx.Done(), jobs }
}

func UnreleasedTrackers(trackers ports.TrackerSongs) UnreleasedPart {
	return func(w *shell.Wiring) { w.Trackers = trackers }
}

func MustUnreleased(svc *shell.UnreleasedService, err error) *shell.UnreleasedService {
	if err != nil {
		panic(err)
	}
	return svc
}
