package catalog_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core/catalog"
	shellcatalog "altune/api/search/internal/shell/catalog"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"testing"
	"time"
)

type feedRig struct {
	mirror *memory.CatalogMirror
	source *memory.CatalogFeed
	book   *logBook
	now    time.Time
	feed   *shellcatalog.Feed
}

func newFeedRig(t *testing.T) *feedRig {
	t.Helper()
	rig := unloadedFeedRig(t)
	fill := func(func(catalog.KeptRow) error) (catalog.Origin, error) { return origin, nil }
	if err := rig.mirror.Load(t.Context(), fill, dumpedAt); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return rig
}

func unloadedFeedRig(t *testing.T) *feedRig {
	t.Helper()
	rig := &feedRig{mirror: memory.NewCatalogMirror(), source: &memory.CatalogFeed{Packets: map[catalog.Sequence]catalog.Packet{}, Errs: map[catalog.Sequence]error{}}, book: &logBook{}, now: dumpedAt.Add(time.Hour)}
	feed, err := shellcatalog.NewFeed(shellcatalog.FeedDeps{Feed: rig.source, Mirror: rig.mirror, Now: func() time.Time { return rig.now }, Logger: slog.New(rig.book)})
	if err != nil {
		t.Fatalf("NewFeed: %v", err)
	}
	rig.feed = feed
	return rig
}

func packetOf(n catalog.Sequence, changes ...catalog.Change) catalog.Packet {
	return catalog.Packet{Origin: catalog.Origin{Schema: 31, Replication: n, SourceAt: dumpedAt.Add(time.Duration(n-191282) * time.Hour)}, Changes: changes}
}

func insertArtist(id, gid, name string) catalog.Change {
	return catalog.Change{Seq: 1, Transaction: 7, Table: "artist", Op: catalog.OpInsert, New: artistRow(id, gid, name).Row}
}

func (r *feedRig) publish(packets ...catalog.Packet) {
	for _, p := range packets {
		r.source.Packets[p.Origin.Replication] = p
	}
}

func (r *feedRig) run(t *testing.T, times int) {
	t.Helper()
	for range times {
		if err := r.feed.Run(t.Context()); err != nil {
			t.Fatalf("Run: %v", err)
		}
	}
}

func (r *feedRig) runStopped(t *testing.T, times int, reason error) {
	t.Helper()
	for range times {
		if err := r.feed.Run(t.Context()); !errors.Is(err, reason) {
			t.Fatalf("Run = %v, want the stopped feed to return %v", err, reason)
		}
	}
}

func (r *feedRig) replication(t *testing.T) catalog.Sequence {
	t.Helper()
	return state(t, r.mirror).Origin.Replication
}

func errorsNamed(b *logBook, msg string) int {
	n := 0
	for _, r := range b.named(msg) {
		if r.level == slog.LevelError {
			n++
		}
	}
	return n
}

func TestNewFeed_RefusesEachMissingCollaborator(t *testing.T) {
	full := shellcatalog.FeedDeps{Feed: &memory.CatalogFeed{}, Mirror: memory.NewCatalogMirror(), Now: func() time.Time { return dumpedAt }, Logger: slog.New(&logBook{})}
	cases := map[error]func(*shellcatalog.FeedDeps){
		shellcatalog.ErrFeedRequired:   func(d *shellcatalog.FeedDeps) { d.Feed = nil },
		shellcatalog.ErrMirrorRequired: func(d *shellcatalog.FeedDeps) { d.Mirror = nil },
		shellcatalog.ErrClockRequired:  func(d *shellcatalog.FeedDeps) { d.Now = nil },
		shellcatalog.ErrLoggerRequired: func(d *shellcatalog.FeedDeps) { d.Logger = nil },
	}
	for want, drop := range cases {
		deps := full
		drop(&deps)
		if _, err := shellcatalog.NewFeed(deps); !errors.Is(err, want) {
			t.Errorf("NewFeed error = %v, want %v", err, want)
		}
	}
}

func TestFeed_AppliesEachPublishedPacketInTurnUntilOneIsNotThereYet(t *testing.T) {
	rig := newFeedRig(t)
	rig.publish(packetOf(191283, insertArtist("1", daftPunk, "Daft Punk")), packetOf(191284))

	rig.run(t, 1)

	if got := rig.replication(t); got != 191284 {
		t.Errorf("replication = %d, want 191284", got)
	}
	if asked := rig.source.Asked(); !slices.Equal(asked, []catalog.Sequence{191283, 191284, 191285}) {
		t.Errorf("asked = %v, want 191283 to 191285: the last is not published yet", asked)
	}
	if artists := ids(rig.mirror.Rows("artist")); !slices.Equal(artists, []int64{1}) {
		t.Errorf("artists = %v, want the packet's artist applied", artists)
	}
}

func TestFeed_AppliesAtMostItsShareOfPacketsInOneRun(t *testing.T) {
	rig := newFeedRig(t)
	for n := catalog.Sequence(191283); n < 191283+30; n++ {
		rig.publish(packetOf(n))
	}

	rig.run(t, 1)

	if got := rig.replication(t); got != 191282+catalog.PacketsPerRun {
		t.Errorf("replication = %d, want %d after one run", got, 191282+catalog.PacketsPerRun)
	}
}

func TestFeed_APacketNotThereYetChangesNothingAndIsAskedAgainNextRun(t *testing.T) {
	rig := newFeedRig(t)

	rig.run(t, 2)

	if got := rig.replication(t); got != 191282 || !slices.Equal(rig.source.Asked(), []catalog.Sequence{191283, 191283}) {
		t.Errorf("replication = %d, asked = %v; want unchanged and 191283 asked once per run", got, rig.source.Asked())
	}
}

func TestFeed_AFailedPacketAppliesNothingAndIsTriedAgainNextRun(t *testing.T) {
	rig := newFeedRig(t)
	rig.source.Errs[191283] = errors.New("unexpected EOF")

	rig.run(t, 1)
	delete(rig.source.Errs, 191283)
	rig.publish(packetOf(191283))
	rig.run(t, 1)

	if got := rig.replication(t); got != 191283 {
		t.Errorf("replication = %d, want 191283 applied on the second run", got)
	}
}

type applyFailsOnce struct {
	*memory.CatalogMirror
	failed bool
}

func (m *applyFailsOnce) Apply(ctx context.Context, applied catalog.Applied, now time.Time) error {
	if !m.failed {
		m.failed = true
		return errors.New("the mirror could not write the packet")
	}
	if err := m.CatalogMirror.Apply(ctx, applied, now); err != nil {
		return fmt.Errorf("apply after the failed one: %w", err)
	}
	return nil
}

func TestFeed_APacketTheMirrorFailsToApplyEndsTheRunAndIsAskedAgainNextRun(t *testing.T) {
	rig := newFeedRig(t)
	feed, err := shellcatalog.NewFeed(shellcatalog.FeedDeps{Feed: rig.source, Mirror: &applyFailsOnce{CatalogMirror: rig.mirror}, Now: func() time.Time { return rig.now }, Logger: slog.New(rig.book)})
	if err != nil {
		t.Fatalf("NewFeed: %v", err)
	}
	rig.publish(packetOf(191283), packetOf(191284))

	if err := feed.Run(t.Context()); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	asked, held := rig.source.Asked(), rig.replication(t)
	if err := feed.Run(t.Context()); err != nil {
		t.Fatalf("second Run: %v", err)
	}

	if !slices.Equal(asked, []catalog.Sequence{191283}) || held != 191282 {
		t.Errorf("after the failed apply asked = %v, replication = %d; want one ask of 191283 and the run ended at 191282", asked, held)
	}
	if got := rig.replication(t); got != 191284 {
		t.Errorf("replication = %d, want 191284 once the next run applies both", got)
	}
}

func TestFeed_ThePacketsTwentyFourthFailureInARowRaisesTheAlert(t *testing.T) {
	rig := newFeedRig(t)
	rig.source.Errs[191283] = errors.New("bad gateway")

	rig.run(t, catalog.FailuresBeforeAlert-1)
	before := errorsNamed(rig.book, "search.catalog.feed_failing")
	rig.run(t, 1)

	if before != 0 || errorsNamed(rig.book, "search.catalog.feed_failing") != 1 {
		t.Errorf("alerts = %d before the 24th failure and %d after, want 0 then 1", before, errorsNamed(rig.book, "search.catalog.feed_failing"))
	}
}

func TestFeed_ASuccessStartsTheCountOfFailuresInARowAgain(t *testing.T) {
	rig := newFeedRig(t)
	rig.source.Errs[191283] = errors.New("bad gateway")
	rig.run(t, catalog.FailuresBeforeAlert-1)
	delete(rig.source.Errs, 191283)
	rig.publish(packetOf(191283))
	rig.source.Errs[191284] = errors.New("bad gateway")

	rig.run(t, catalog.FailuresBeforeAlert-1)

	if got := rig.replication(t); got != 191283 || errorsNamed(rig.book, "search.catalog.feed_failing") != 0 {
		t.Errorf("replication = %d, alerts = %d; want 191283 applied and no alert: 23 failures, a success, then 23 more are never 24 in a row", got, errorsNamed(rig.book, "search.catalog.feed_failing"))
	}
}

func TestFeed_AStoppedFeedReturnsWhyItStoppedOnTheRunThatStopsItAndEveryRunAfter(t *testing.T) {
	rig := newFeedRig(t)
	rig.source.Errs[191283] = catalog.ErrFeedRefused

	first, second := rig.feed.Run(t.Context()), rig.feed.Run(t.Context())

	if !errors.Is(first, catalog.ErrFeedRefused) || !errors.Is(second, catalog.ErrFeedRefused) {
		t.Errorf("Run = %v, then %v; want both to return the refusal, so job health shows the feed stopped", first, second)
	}
}

func TestFeed_ARefusedTokenStopsTheFeedWithoutAskingAgain(t *testing.T) {
	rig := newFeedRig(t)
	rig.source.Errs[191283] = catalog.ErrFeedRefused

	rig.runStopped(t, 3, catalog.ErrFeedRefused)

	if asked := rig.source.Asked(); len(asked) != 1 || errorsNamed(rig.book, "search.catalog.feed_stopped") != 1 {
		t.Errorf("asked = %v, stop alerts = %d; want one ask and one stop alert", asked, errorsNamed(rig.book, "search.catalog.feed_stopped"))
	}
}

func TestFeed_APacketOfAnotherSchemaAppliesNothingAndStopsTheFeed(t *testing.T) {
	rig := newFeedRig(t)
	changed := packetOf(191283, insertArtist("1", daftPunk, "Daft Punk"))
	changed.Origin.Schema = 32
	rig.publish(changed, packetOf(191284))

	rig.runStopped(t, 2, catalog.ErrSchemaChanged)

	if got := rig.replication(t); got != 191282 || len(rig.mirror.Rows("artist")) != 0 {
		t.Errorf("replication = %d with %d artists, want nothing applied", got, len(rig.mirror.Rows("artist")))
	}
	if len(rig.source.Asked()) != 1 || errorsNamed(rig.book, "search.catalog.feed_stopped") != 1 {
		t.Errorf("asked = %v, want one ask and the feed stopped with an alert", rig.source.Asked())
	}
}

func TestFeed_APacketWhoseKeptRowLacksAColumnAppliesNothingAndIsTriedAgain(t *testing.T) {
	rig := newFeedRig(t)
	broken := catalog.Change{Seq: 1, Transaction: 7, Table: "artist", Op: catalog.OpInsert, New: catalog.Fields{"id": catalog.Text("1")}}
	rig.publish(packetOf(191283, broken))

	rig.run(t, 2)

	if got := rig.replication(t); got != 191282 || !slices.Equal(rig.source.Asked(), []catalog.Sequence{191283, 191283}) {
		t.Errorf("replication = %d, asked = %v; want nothing applied and the packet asked again", got, rig.source.Asked())
	}
}

func TestFeed_AnUnloadedMirrorAsksForNoPacket(t *testing.T) {
	rig := unloadedFeedRig(t)

	rig.run(t, 1)

	if asked := rig.source.Asked(); len(asked) != 0 {
		t.Errorf("asked = %v, want none before the first load", asked)
	}
}

func TestFeed_AMirrorWhoseSourceIsADayOldRaisesTheBehindAlert(t *testing.T) {
	rig := newFeedRig(t)
	rig.now = dumpedAt.Add(23 * time.Hour)
	rig.run(t, 1)
	current := errorsNamed(rig.book, "search.catalog.feed_behind")
	rig.now = dumpedAt.Add(catalog.BehindAfter)

	rig.run(t, 1)

	if current != 0 || errorsNamed(rig.book, "search.catalog.feed_behind") != 1 {
		t.Errorf("behind alerts = %d at 23 h and %d at 24 h, want 0 then 1", current, errorsNamed(rig.book, "search.catalog.feed_behind"))
	}
}
