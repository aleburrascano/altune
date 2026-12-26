package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"slices"
	"testing"
	"time"
)

var storeNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func wantedSong(id core.ProviderExternalID) store.Wanted {
	return store.Wanted{Key: store.Key{Kind: find.KindTrack, YouTube: id}, Title: "back to friends", Artist: "sombr", Length: music.KnownTrackLength(200)}
}

func StoreQueueContract(t *testing.T, newQueue func(t *testing.T, capacity int) ports.StoreQueue) {
	t.Helper()
	contracts := map[string]func(*testing.T, func(*testing.T, int) ports.StoreQueue){
		"a wanted item is queued once with its catalog text and is due at once": contractQueueOnce,
		"items past the cap are refused and counted, in the order given":        contractQueueCap,
		"an item already queued is not refused at the cap":                      contractQueueKnownAtCap,
		"only due items are taken, oldest first":                                contractQueueDueOldestFirst,
		"a postponed item keeps its tries":                                      contractQueuePostponeTries,
		"a checked channel is read back":                                        contractQueueChannel,
		"a finished item leaves the queue":                                      contractQueueFinish,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newQueue) })
	}
}

func mustWant(t *testing.T, q ports.StoreQueue, at time.Time, wanted ...store.Wanted) int {
	t.Helper()
	refused, err := q.Want(t.Context(), wanted, at)
	if err != nil {
		t.Fatalf("Want: %v", err)
	}
	return refused
}

func mustDue(t *testing.T, q ports.StoreQueue, at time.Time) []store.Queued {
	t.Helper()
	due, err := q.Due(t.Context(), at, 10)
	if err != nil {
		t.Fatalf("Due: %v", err)
	}
	return due
}

func dueKeys(due []store.Queued) []core.ProviderExternalID {
	ids := make([]core.ProviderExternalID, len(due))
	for i, d := range due {
		ids[i] = d.Wanted.Key.YouTube
	}
	return ids
}

func contractQueueOnce(t *testing.T, newQueue func(*testing.T, int) ports.StoreQueue) {
	q := newQueue(t, store.QueueCap)
	album := store.Wanted{Key: store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum}

	first := mustWant(t, q, storeNow, wantedSong("c-8abSPAPOU"), album)
	again := mustWant(t, q, storeNow.Add(time.Minute), wantedSong("c-8abSPAPOU"))
	due := mustDue(t, q, storeNow.Add(time.Minute))

	if first != 0 || again != 0 || len(due) != 2 {
		t.Fatalf("refused %d then %d, due %+v; want nothing refused and both due once", first, again, due)
	}
	if due[0].Wanted != wantedSong("c-8abSPAPOU") || due[1].Wanted != album || due[0].Tries != 0 || due[0].ChannelChecked {
		t.Errorf("due = %+v, want the song then the album with their catalog text, untried", due)
	}
}

func contractQueueCap(t *testing.T, newQueue func(*testing.T, int) ports.StoreQueue) {
	q := newQueue(t, 2)

	refused := mustWant(t, q, storeNow, wantedSong("a"), wantedSong("b"), wantedSong("c"))
	later := mustWant(t, q, storeNow, wantedSong("d"))

	if refused != 1 || later != 1 || !slices.Equal(dueKeys(mustDue(t, q, storeNow)), []core.ProviderExternalID{"a", "b"}) {
		t.Errorf("refused %d then %d, due %v; want one refused each time and a, b kept", refused, later, dueKeys(mustDue(t, q, storeNow)))
	}
}

func contractQueueKnownAtCap(t *testing.T, newQueue func(*testing.T, int) ports.StoreQueue) {
	q := newQueue(t, 1)
	mustWant(t, q, storeNow, wantedSong("a"))

	refused := mustWant(t, q, storeNow, wantedSong("a"))

	if refused != 0 {
		t.Errorf("refused %d, want an item already queued not refused", refused)
	}
}

const (
	queueBeforePostponed = 2 * time.Minute
	queueAfterPostponed  = 2 * time.Hour
)

func contractQueueDueOldestFirst(t *testing.T, newQueue func(*testing.T, int) ports.StoreQueue) {
	q := newQueue(t, store.QueueCap)
	mustWant(t, q, storeNow, wantedSong("old"))
	mustWant(t, q, storeNow.Add(time.Minute), wantedSong("new"))
	if err := q.Postpone(t.Context(), wantedSong("old").Key, storeNow.Add(time.Hour), 1); err != nil {
		t.Fatalf("Postpone: %v", err)
	}

	before := dueKeys(mustDue(t, q, storeNow.Add(queueBeforePostponed)))
	after := dueKeys(mustDue(t, q, storeNow.Add(queueAfterPostponed)))

	if !slices.Equal(before, []core.ProviderExternalID{"new"}) || !slices.Equal(after, []core.ProviderExternalID{"old", "new"}) {
		t.Errorf("due = %v then %v, want only new while old waits, then old first", before, after)
	}
}

func contractQueuePostponeTries(t *testing.T, newQueue func(*testing.T, int) ports.StoreQueue) {
	q := newQueue(t, store.QueueCap)
	mustWant(t, q, storeNow, wantedSong("a"))
	if err := q.Postpone(t.Context(), wantedSong("a").Key, storeNow.Add(time.Second), 3); err != nil {
		t.Fatalf("Postpone: %v", err)
	}

	due := mustDue(t, q, storeNow.Add(time.Minute))

	if len(due) != 1 || due[0].Tries != 3 {
		t.Errorf("due = %+v, want a with 3 tries", due)
	}
}

func contractQueueChannel(t *testing.T, newQueue func(*testing.T, int) ports.StoreQueue) {
	q := newQueue(t, store.QueueCap)
	artist := store.Wanted{Key: store.Key{Kind: find.KindArtist, YouTube: "UCyI0V6RmULLsRxegMTCmkWQ"}, Title: "sombr"}
	mustWant(t, q, storeNow, artist)
	if err := q.CheckedChannel(t.Context(), artist.Key); err != nil {
		t.Fatalf("CheckedChannel: %v", err)
	}

	due := mustDue(t, q, storeNow)

	if len(due) != 1 || !due[0].ChannelChecked {
		t.Errorf("due = %+v, want the artist with its channel checked", due)
	}
}

func contractQueueFinish(t *testing.T, newQueue func(*testing.T, int) ports.StoreQueue) {
	q := newQueue(t, store.QueueCap)
	mustWant(t, q, storeNow, wantedSong("a"), wantedSong("b"))
	if err := q.Finish(t.Context(), wantedSong("a").Key); err != nil {
		t.Fatalf("Finish: %v", err)
	}

	if got := dueKeys(mustDue(t, q, storeNow)); !slices.Equal(got, []core.ProviderExternalID{"b"}) {
		t.Errorf("due = %v, want only b", got)
	}
}
