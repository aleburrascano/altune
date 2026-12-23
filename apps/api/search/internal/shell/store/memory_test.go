package store_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	shellstore "altune/api/search/internal/shell/store"
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

type launched struct {
	label  string
	budget time.Duration
}

type nowLauncher struct{ runs []launched }

func (l *nowLauncher) LaunchWithin(parent context.Context, label string, budget time.Duration, fn func(ctx context.Context)) bool {
	l.runs = append(l.runs, launched{label: label, budget: budget})
	fn(parent)
	return true
}

type memoryRig struct {
	facts    *memory.StoreFacts
	queue    *memory.StoreQueue
	launcher *nowLauncher
	memory   *shellstore.Memory
}

const (
	readTimeout  = 20 * time.Millisecond
	writeTimeout = 250 * time.Millisecond
)

func memoryDeps(facts *memory.StoreFacts, queue *memory.StoreQueue, launcher *nowLauncher) shellstore.MemoryDeps {
	return shellstore.MemoryDeps{
		Facts: facts, Queue: queue, Launcher: launcher, Now: func() time.Time { return fillStart },
		Logger: quietLogger(), ReadTimeout: readTimeout, WriteTimeout: writeTimeout,
	}
}

func newMemoryRig(t *testing.T) *memoryRig {
	t.Helper()
	rig := &memoryRig{facts: memory.NewStoreFacts(), queue: memory.NewStoreQueue(store.QueueCap), launcher: &nowLauncher{}}
	m, err := shellstore.NewMemory(memoryDeps(rig.facts, rig.queue, rig.launcher))
	if err != nil {
		t.Fatalf("NewMemory: %v", err)
	}
	rig.memory = m
	return rig
}

func youtube(id core.ProviderExternalID) []core.ProviderLink {
	return []core.ProviderLink{{Provider: core.ProviderYouTube, ExternalID: id}}
}

func lp() find.Result {
	return find.Result{Kind: find.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: core.RecordTypeAlbum, Sources: youtube(lpKey.YouTube)}
}

func TestNewMemory_RefusesEachMissingCollaboratorAndATimeoutThatIsNotPositive(t *testing.T) {
	cases := map[error]func(*shellstore.MemoryDeps){
		shellstore.ErrFactsRequired:    func(d *shellstore.MemoryDeps) { d.Facts = nil },
		shellstore.ErrQueueRequired:    func(d *shellstore.MemoryDeps) { d.Queue = nil },
		shellstore.ErrLauncherRequired: func(d *shellstore.MemoryDeps) { d.Launcher = nil },
		shellstore.ErrClockRequired:    func(d *shellstore.MemoryDeps) { d.Now = nil },
		shellstore.ErrLoggerRequired:   func(d *shellstore.MemoryDeps) { d.Logger = nil },
		shellstore.ErrTimeoutRequired:  func(d *shellstore.MemoryDeps) { d.ReadTimeout = 0 },
	}
	for want, drop := range cases {
		deps := memoryDeps(memory.NewStoreFacts(), memory.NewStoreQueue(1), &nowLauncher{})
		drop(&deps)
		if _, err := shellstore.NewMemory(deps); !errors.Is(err, want) {
			t.Errorf("NewMemory error = %v, want %v", err, want)
		}
	}
}

func TestMemory_RecallFillsWhatTheStoreKnowsIntoTheCopies(t *testing.T) {
	rig := newMemoryRig(t)
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{group})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := errors.Join(
		rig.facts.SaveLink(ctx, lpKey, link, fillStart),
		rig.facts.SaveReleaseGroup(ctx, store.ReleaseGroup{MusicBrainz: group, Title: "I Barely Know Her", Release: core.RecordTypeAlbum, Year: 2025}, fillStart),
	); err != nil {
		t.Fatal(err)
	}

	got, err := rig.memory.Recall(ctx, find.Copies{Results: []find.Result{lp()}})

	if err != nil || len(got.Results) != 1 || got.Results[0].Year != 2025 || got.Results[0].MusicBrainz != group || !got.Results[0].Stored {
		t.Errorf("Recall = %+v, %v; want the album of 2025 with its MusicBrainz id", got, err)
	}
}

func TestMemory_AStoreSlowerThanTheReadTimeoutLeavesTheCopiesAsYouTubeGaveThem(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Block = true
	copies := find.Copies{Results: []find.Result{lp()}}

	got, err := rig.memory.Recall(t.Context(), copies)

	if err != nil || len(got.Results) != 1 || got.Results[0].Stored || got.Results[0].Year != 0 {
		t.Errorf("Recall = %+v, %v; want the copies unchanged and no error", got, err)
	}
}

func TestMemory_AFailingStoreLeavesTheCopiesAsYouTubeGaveThem(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Err = errors.New("connection refused")

	got, err := rig.memory.Recall(t.Context(), find.Copies{Results: []find.Result{lp()}})

	if err != nil || len(got.Results) != 1 || got.Results[0].Stored {
		t.Errorf("Recall = %+v, %v; want the copies unchanged and no error", got, err)
	}
}

func TestMemory_RememberQueuesTheShownItemsWithoutALinkOffTheRequestWithinItsWriteTimeout(t *testing.T) {
	rig := newMemoryRig(t)
	stored := lp()
	stored.Stored = true
	track := find.Result{Kind: find.KindTrack, Title: "back to friends", Artists: []string{"sombr"}, Sources: youtube(songKey.YouTube)}
	slate := find.Slate{Top: &stored, Sections: []find.Section{{Kind: find.KindTrack, Results: []find.Result{track}}}}

	got, err := rig.memory.Remember(t.Context(), slate)

	if err != nil || got.Top != slate.Top {
		t.Errorf("Remember = %+v, %v; want the slate as it was", got, err)
	}
	if len(rig.launcher.runs) != 1 || rig.launcher.runs[0].budget != writeTimeout {
		t.Errorf("launched = %+v, want one run off the request with the write timeout", rig.launcher.runs)
	}
	due, err := rig.queue.Due(t.Context(), fillStart, 10)
	keys := make([]store.Key, 0, len(due))
	for _, d := range due {
		keys = append(keys, d.Wanted.Key)
	}
	if err != nil || !slices.Equal(keys, []store.Key{songKey}) {
		t.Errorf("queued = %v, %v; want only the track that has no link", keys, err)
	}
}
