package catalog_test

import (
	"altune/api/search/internal/core/catalog"
	"errors"
	"slices"
	"testing"
	"time"
)

var dumpedAt = time.Date(2026, 12, 16, 0, 28, 10, 0, time.UTC)

func loadedAt(replication catalog.Sequence) catalog.State {
	return catalog.State{Loaded: true, Origin: catalog.Origin{Schema: 31, Replication: replication, SourceAt: dumpedAt}, AppliedAt: dumpedAt}
}

func TestNewSequence_IsAWholeNumberAboveZero(t *testing.T) {
	if got, err := catalog.NewSequence(191282); err != nil || got != 191282 {
		t.Errorf("NewSequence(191282) = %d, %v; want 191282", got, err)
	}
	for _, n := range []int64{0, -1} {
		if _, err := catalog.NewSequence(n); !errors.Is(err, catalog.ErrBadSequence) {
			t.Errorf("NewSequence(%d) = %v, want ErrBadSequence", n, err)
		}
	}
}

func TestParseOp_ReadsInsertUpdateAndDelete(t *testing.T) {
	for text, want := range map[string]catalog.Op{"i": catalog.OpInsert, "u": catalog.OpUpdate, "d": catalog.OpDelete} {
		if got, err := catalog.ParseOp(text); err != nil || got != want {
			t.Errorf("ParseOp(%q) = %d, %v; want %d", text, got, err, want)
		}
	}
	if _, err := catalog.ParseOp("t"); !errors.Is(err, catalog.ErrBadOp) {
		t.Errorf("ParseOp(t) = %v, want ErrBadOp", err)
	}
}

func TestFeedNext_FetchesThePacketAfterTheMirrorsSequence(t *testing.T) {
	got := catalog.FeedNext(loadedAt(191282), nil)

	if !got.Fetch || got.Packet != 191283 || got.Reason != nil {
		t.Errorf("FeedNext = %+v, want packet 191283 fetched", got)
	}
}

func TestFeedNext_AnUnloadedMirrorFetchesNothing(t *testing.T) {
	got := catalog.FeedNext(catalog.State{}, nil)

	if got.Fetch || !errors.Is(got.Reason, catalog.ErrNotLoaded) {
		t.Errorf("FeedNext = %+v, want nothing fetched because the mirror is not loaded", got)
	}
}

func TestFeedNext_AStoppedFeedFetchesNothingAndKeepsItsReason(t *testing.T) {
	got := catalog.FeedNext(loadedAt(191282), catalog.ErrFeedRefused)

	if got.Fetch || !errors.Is(got.Reason, catalog.ErrFeedRefused) {
		t.Errorf("FeedNext = %+v, want nothing fetched and the refusal as the reason", got)
	}
}

func TestCheck_APacketOfAnotherSchemaStopsTheFeed(t *testing.T) {
	packet := catalog.Packet{Origin: catalog.Origin{Schema: 32, Replication: 191283}}

	if err := catalog.Check(loadedAt(191282), packet); !errors.Is(err, catalog.ErrSchemaChanged) {
		t.Errorf("Check = %v, want ErrSchemaChanged", err)
	}
}

func TestCheck_OnlyTheNextPacketFollowsTheMirror(t *testing.T) {
	next := catalog.Packet{Origin: catalog.Origin{Schema: 31, Replication: 191283}}
	skipped := catalog.Packet{Origin: catalog.Origin{Schema: 31, Replication: 191284}}

	if err := catalog.Check(loadedAt(191282), next); err != nil {
		t.Errorf("Check(next packet) = %v, want nil", err)
	}
	if err := catalog.Check(loadedAt(191282), skipped); !errors.Is(err, catalog.ErrOutOfOrder) {
		t.Errorf("Check(a skipped packet) = %v, want ErrOutOfOrder", err)
	}
}

func TestStatusOf_TheFeedIsBehindOnceItsSourceIsADayOld(t *testing.T) {
	state := loadedAt(191282)

	if got := catalog.StatusOf(state, dumpedAt.Add(23*time.Hour)); got != catalog.StatusCurrent {
		t.Errorf("StatusOf after 23 h = %d, want current", got)
	}
	if got := catalog.StatusOf(state, dumpedAt.Add(24*time.Hour)); got != catalog.StatusBehind {
		t.Errorf("StatusOf after 24 h = %d, want behind", got)
	}
	if got := catalog.StatusOf(catalog.State{}, dumpedAt); got != catalog.StatusBehind {
		t.Errorf("StatusOf of an unloaded mirror = %d, want behind", got)
	}
}

func channelURL(id string) catalog.Fields {
	return catalog.Fields{"id": catalog.Text(id), "gid": catalog.Text(daftPunk), "url": catalog.Text("https://www.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q"), "edits_pending": catalog.Text("0")}
}

func discogsURL(id string) catalog.Fields {
	return catalog.Fields{"id": catalog.Text(id), "gid": catalog.Text(daftPunk), "url": catalog.Text("https://www.discogs.com/artist/1289"), "edits_pending": catalog.Text("0")}
}

func TestWritesOf_AChangeToATableNotKeptChangesNothing(t *testing.T) {
	got, err := catalog.WritesOf([]catalog.Change{{Seq: 1, Transaction: 9, Table: "recording", Op: catalog.OpInsert, New: catalog.Fields{"id": catalog.Text("1")}}})

	if err != nil || len(got) != 0 {
		t.Errorf("WritesOf = %+v, %v; want no write", got, err)
	}
}

func TestWritesOf_AnInsertUpsertsTheKeptRowAndADeleteDeletesByKey(t *testing.T) {
	got, err := catalog.WritesOf([]catalog.Change{
		{Seq: 1, Transaction: 9, Table: "artist", Op: catalog.OpInsert, New: artistRow()},
		{Seq: 2, Transaction: 9, Table: "url", Op: catalog.OpDelete, Old: channelURL("9")},
	})

	if err != nil || len(got) != 2 {
		t.Fatalf("WritesOf = %+v, %v; want an upsert and a delete", got, err)
	}
	if got[0].Kind != catalog.WriteUpsert || got[0].Table != "artist" || len(got[0].Row.Cells) != 4 || got[0].Row.Cells[2].Text != "Daft Punk" {
		t.Errorf("first write = %+v, want the artist upserted", got[0])
	}
	if got[1].Kind != catalog.WriteDelete || got[1].Table != "url" || !slices.Equal(got[1].Key, []catalog.Cell{{Kind: catalog.ColumnInt, Int: 9}}) {
		t.Errorf("second write = %+v, want url 9 deleted by its key", got[1])
	}
}

func TestWritesOf_AnUpdateThatMovesAURLOffTheKeptHostsOnlyDeletesIt(t *testing.T) {
	got, err := catalog.WritesOf([]catalog.Change{{Seq: 1, Transaction: 9, Table: "url", Op: catalog.OpUpdate, Old: channelURL("9"), New: discogsURL("9")}})

	if err != nil || len(got) != 1 || got[0].Kind != catalog.WriteDelete || got[0].Key[0].Int != 9 {
		t.Errorf("WritesOf = %+v, %v; want url 9 deleted only", got, err)
	}
}

func TestWritesOf_AnUpdateCarryingOnlyItsChangedColumnsUpsertsTheOldRowWithThem(t *testing.T) {
	got, err := catalog.WritesOf([]catalog.Change{{Seq: 1, Transaction: 9, Table: "artist", Op: catalog.OpUpdate, Old: artistRow(), New: catalog.Fields{"name": catalog.Text("Daft Punk (duo)")}}})

	if err != nil || len(got) != 2 || got[0].Kind != catalog.WriteDelete || got[0].Key[0].Int != 1 || got[1].Kind != catalog.WriteUpsert {
		t.Fatalf("WritesOf = %+v, %v; want artist 1 deleted then upserted", got, err)
	}
	if cells := got[1].Row.Cells; cells[1].Text != daftPunk || cells[2].Text != "Daft Punk (duo)" || cells[3].Int != 73 {
		t.Errorf("upserted cells = %+v, want the old gid and area with the new name", cells)
	}
}

func TestWritesOf_AKeptRowThatLacksAKeptColumnFailsThePacket(t *testing.T) {
	_, err := catalog.WritesOf([]catalog.Change{{Seq: 1, Transaction: 9, Table: "artist", Op: catalog.OpInsert, New: catalog.Fields{"id": catalog.Text("1")}}})

	if !errors.Is(err, catalog.ErrMissingColumn) {
		t.Errorf("WritesOf = %v, want ErrMissingColumn", err)
	}
}

func TestWritesOf_TransactionsApplyInTheOrderOfTheirLastStatementAndEachInItsOwnOrder(t *testing.T) {
	tag := func(seq int64, transaction int64, id string) catalog.Change {
		return catalog.Change{Seq: seq, Transaction: transaction, Table: "tag", Op: catalog.OpInsert, New: catalog.Fields{"id": catalog.Text(id), "name": catalog.Text("house"), "ref_count": catalog.Text("1")}}
	}

	got, err := catalog.WritesOf([]catalog.Change{tag(4, 10, "4"), tag(1, 10, "1"), tag(3, 9, "3"), tag(2, 9, "2")})

	var order []int64
	for _, w := range got {
		order = append(order, w.Row.Cells[0].Int)
	}
	if err != nil || !slices.Equal(order, []int64{2, 3, 1, 4}) {
		t.Errorf("write order = %v, %v; want [2 3 1 4]: transaction 9 ends at statement 3, before transaction 10 ends at 4", order, err)
	}
}

func TestWritesOf_TransactionsEndingAtTheSameStatementApplyInTheOrderOfTheirIDs(t *testing.T) {
	tag := func(seq int64, transaction int64, id string) catalog.Change {
		return catalog.Change{Seq: seq, Transaction: transaction, Table: "tag", Op: catalog.OpInsert, New: catalog.Fields{"id": catalog.Text(id), "name": catalog.Text("house"), "ref_count": catalog.Text("1")}}
	}

	got, err := catalog.WritesOf([]catalog.Change{tag(5, 12, "12"), tag(5, 11, "11")})

	var order []int64
	for _, w := range got {
		order = append(order, w.Row.Cells[0].Int)
	}
	if err != nil || !slices.Equal(order, []int64{11, 12}) {
		t.Errorf("write order = %v, %v; want [11 12]: two transactions that end at one statement number apply in id order, whatever order they came in", order, err)
	}
}
