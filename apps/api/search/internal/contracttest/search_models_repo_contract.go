package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

type ModelRegistryUnderTest interface {
	ports.ModelRegistry
}

const (
	modelDocA = `{"version":1,"weights":[0.5,-1.25],"training_data_hash":"a"}`
	modelDocB = `{"version":1,"weights":[2],"training_data_hash":"b"}`
)

func ModelRegistryContract(t *testing.T, newRegistry func(t *testing.T) ModelRegistryUnderTest) {
	t.Helper()
	contracts := map[string]func(*testing.T, ModelRegistryUnderTest){
		"a kind with no pointer reads as absent":                    contractModelNoPointer,
		"a published model is live and reads back as published":     contractModelPublishGoesLive,
		"a second publish moves the pointer and keeps the first":    contractModelPublishKeepsHistory,
		"pointing at an earlier version rolls back":                 contractModelRollback,
		"the two kinds keep separate pointers":                      contractModelKindsApart,
		"pointing at an unknown id or another kind is refused":      contractModelPointRefused,
		"a bad publication is refused and leaves the pointer alone": contractModelPublishRefused,
		"an unknown kind is refused on every call":                  contractModelUnknownKind,
		"a listing is newest first and marks the live version":      contractModelListing,
		"a listing is bounded and refuses a limit out of range":     contractModelListingBounds,
		"pointing pins the kind until it is unpinned":               contractModelPin,
		"recent versions come newest first with their documents":    contractModelRecent,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRegistry(t)) })
	}
}

func publishModel(t *testing.T, r ModelRegistryUnderTest, kind core.ModelKind, doc string) core.ModelID {
	t.Helper()
	if err := r.Unpin(t.Context(), kind, "contract setup"); err != nil {
		t.Fatalf("Unpin %s: %v", kind, err)
	}
	id, err := r.Publish(t.Context(), kind, []byte(doc), "hash", "contract-test", "contract")
	if err != nil {
		t.Fatalf("Publish %s: %v", kind, err)
	}
	return id
}

func requireLive(t *testing.T, r ModelRegistryUnderTest, kind core.ModelKind, wantID core.ModelID, wantDoc string) {
	t.Helper()
	got, ok, err := r.Live(t.Context(), kind)
	if err != nil || !ok {
		t.Fatalf("Live %s = ok %v, err %v; want model %d", kind, ok, err, wantID)
	}
	if got.ID != wantID {
		t.Errorf("Live %s is model %d, want %d", kind, got.ID, wantID)
	}
	if !sameJSON(t, got.Document, []byte(wantDoc)) {
		t.Errorf("Live %s document = %s, want %s", kind, got.Document, wantDoc)
	}
}

func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("document is not JSON: %v", err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("want is not JSON: %v", err)
	}
	return reflect.DeepEqual(x, y)
}

func contractModelNoPointer(t *testing.T, r ModelRegistryUnderTest) {
	_, ok, err := r.Live(t.Context(), core.ModelKindSameItem)
	if err != nil || ok {
		t.Fatalf("Live on an empty registry = ok %v, err %v; want absent and no error", ok, err)
	}
}

func contractModelPublishGoesLive(t *testing.T, r ModelRegistryUnderTest) {
	id := publishModel(t, r, core.ModelKindVotes, modelDocA)
	requireLive(t, r, core.ModelKindVotes, id, modelDocA)
}

func contractModelPublishKeepsHistory(t *testing.T, r ModelRegistryUnderTest) {
	first := publishModel(t, r, core.ModelKindSameItem, modelDocA)
	second := publishModel(t, r, core.ModelKindSameItem, modelDocB)
	if first == second {
		t.Fatalf("two publishes returned the same id %d", first)
	}
	requireLive(t, r, core.ModelKindSameItem, second, modelDocB)
	if err := r.Point(t.Context(), core.ModelKindSameItem, first, "check it is kept"); err != nil {
		t.Fatalf("the first version was not kept: %v", err)
	}
}

func contractModelRollback(t *testing.T, r ModelRegistryUnderTest) {
	first := publishModel(t, r, core.ModelKindSameItem, modelDocA)
	publishModel(t, r, core.ModelKindSameItem, modelDocB)
	if err := r.Point(t.Context(), core.ModelKindSameItem, first, "rollback"); err != nil {
		t.Fatalf("Point: %v", err)
	}
	requireLive(t, r, core.ModelKindSameItem, first, modelDocA)
}

func contractModelKindsApart(t *testing.T, r ModelRegistryUnderTest) {
	same := publishModel(t, r, core.ModelKindSameItem, modelDocA)
	votes := publishModel(t, r, core.ModelKindVotes, modelDocB)
	requireLive(t, r, core.ModelKindSameItem, same, modelDocA)
	requireLive(t, r, core.ModelKindVotes, votes, modelDocB)
}

func contractModelPointRefused(t *testing.T, r ModelRegistryUnderTest) {
	same := publishModel(t, r, core.ModelKindSameItem, modelDocA)
	votes := publishModel(t, r, core.ModelKindVotes, modelDocB)
	for name, tc := range map[string]struct {
		kind core.ModelKind
		id   core.ModelID
	}{
		"an id nobody published":    {core.ModelKindSameItem, votes + same + 1000},
		"an id of the other kind":   {core.ModelKindSameItem, votes},
		"an id below every version": {core.ModelKindVotes, 0},
	} {
		if err := r.Point(t.Context(), tc.kind, tc.id, "x"); !errors.Is(err, core.ErrModelNotFound) {
			t.Errorf("Point %s: err = %v, want ErrModelNotFound", name, err)
		}
	}
	requireLive(t, r, core.ModelKindSameItem, same, modelDocA)
	requireLive(t, r, core.ModelKindVotes, votes, modelDocB)
}

func contractModelPublishRefused(t *testing.T, r ModelRegistryUnderTest) {
	id := publishModel(t, r, core.ModelKindVotes, modelDocA)
	ctx := t.Context()
	for name, tc := range map[string]struct{ doc, hash, by, why string }{
		"a document that is not JSON": {`{`, "h", "by", "why"},
		"a document that is an array": {`[1]`, "h", "by", "why"},
		"an empty document":           {``, "h", "by", "why"},
		"no training data hash":       {modelDocB, "", "by", "why"},
		"no author":                   {modelDocB, "h", "", "why"},
		"no reason":                   {modelDocB, "h", "by", ""},
	} {
		if _, err := r.Publish(ctx, core.ModelKindVotes, []byte(tc.doc), tc.hash, tc.by, tc.why); !errors.Is(err, core.ErrModelInvalid) {
			t.Errorf("Publish with %s: err = %v, want ErrModelInvalid", name, err)
		}
	}
	if err := r.Point(ctx, core.ModelKindVotes, id, ""); !errors.Is(err, core.ErrModelInvalid) {
		t.Errorf("Point without a reason: err = %v, want ErrModelInvalid", err)
	}
	requireLive(t, r, core.ModelKindVotes, id, modelDocA)
}

func contractModelListing(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	first := publishModel(t, r, core.ModelKindSameItem, modelDocA)
	second, err := r.Publish(ctx, core.ModelKindSameItem, []byte(modelDocB), "hash-b", "refit", "adopted: worse on none")
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	votes := publishModel(t, r, core.ModelKindVotes, modelDocA)
	listing, err := r.List(ctx, core.ModelKindSameItem, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(listing) < 2 || listing[0].ID != second || listing[1].ID != first {
		t.Fatalf("List = %+v, want the two versions this test published newest first: [%d %d]", listing, second, first)
	}
	for _, row := range listing {
		if row.ID == votes {
			t.Fatalf("List of one kind holds version %d of the other kind", votes)
		}
	}
	newest := listing[0]
	if !newest.Live || listing[1].Live {
		t.Errorf("live markers = %v %v, want the newest only", newest.Live, listing[1].Live)
	}
	if newest.CreatedBy != "refit" || newest.Reason != "adopted: worse on none" || newest.TrainingDataHash != "hash-b" || newest.CreatedAt.IsZero() {
		t.Errorf("listing row = %+v, want the author, reason, hash and a creation time as published", newest)
	}
	if err := r.Point(ctx, core.ModelKindSameItem, first, "rollback"); err != nil {
		t.Fatalf("Point: %v", err)
	}
	listing, err = r.List(ctx, core.ModelKindSameItem, 10)
	if err != nil || !listing[1].Live || listing[0].Live {
		t.Errorf("after a rollback the live marker = %v %v (err %v), want the first version only", listing[0].Live, listing[1].Live, err)
	}
}

func contractModelPin(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	first := publishModel(t, r, core.ModelKindSameItem, modelDocA)
	publishModel(t, r, core.ModelKindSameItem, modelDocB)
	if err := r.Point(ctx, core.ModelKindSameItem, first, "rollback"); err != nil {
		t.Fatalf("Point: %v", err)
	}
	live, _, err := r.Live(ctx, core.ModelKindSameItem)
	if err != nil || !live.Pinned {
		t.Fatalf("after Point: pinned = %v (err %v), want pinned", live.Pinned, err)
	}
	if _, err := r.Publish(ctx, core.ModelKindSameItem, []byte(modelDocB), "h", "refit", "adopted"); !errors.Is(err, core.ErrModelPinned) {
		t.Fatalf("Publish while pinned: err = %v, want ErrModelPinned", err)
	}
	requireLive(t, r, core.ModelKindSameItem, first, modelDocA)
	listing, err := r.List(ctx, core.ModelKindSameItem, 10)
	if err != nil || !pinnedIn(listing) {
		t.Errorf("listing = %+v (err %v), want the live version marked pinned", listing, err)
	}
	if err := r.Unpin(ctx, core.ModelKindSameItem, "back to refits"); err != nil {
		t.Fatalf("Unpin: %v", err)
	}
	if _, err := r.Publish(ctx, core.ModelKindSameItem, []byte(modelDocB), "h", "refit", "adopted"); err != nil {
		t.Errorf("Publish after Unpin: %v", err)
	}
}

func pinnedIn(listing []core.ModelListing) bool {
	for _, m := range listing {
		if m.Pinned {
			return true
		}
	}
	return false
}

func contractModelRecent(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	first := publishModel(t, r, core.ModelKindVotes, modelDocA)
	second := publishModel(t, r, core.ModelKindVotes, modelDocB)
	versions, err := r.Versions(ctx, core.ModelKindVotes)
	if err != nil || len(versions) < 2 || versions[0].ID != second || versions[1].ID != first || len(versions[0].Document) == 0 {
		t.Fatalf("Versions = %+v (err %v), want [%d %d ...] newest first with documents", versions, err, second, first)
	}
}

func contractModelListingBounds(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	publishModel(t, r, core.ModelKindVotes, modelDocA)
	publishModel(t, r, core.ModelKindVotes, modelDocB)
	listing, err := r.List(ctx, core.ModelKindVotes, 1)
	if err != nil || len(listing) != 1 {
		t.Fatalf("List with limit 1 = %d rows, err %v; want one", len(listing), err)
	}
	for _, limit := range []int{0, -1, core.MaxModelListing + 1} {
		if _, err := r.List(ctx, core.ModelKindVotes, limit); !errors.Is(err, core.ErrListingLimit) {
			t.Errorf("List with limit %d: err = %v, want ErrListingLimit", limit, err)
		}
	}
	other, err := r.List(ctx, core.ModelKindSameItem, 5)
	if err != nil || len(other) > 5 {
		t.Errorf("List of the other kind = %d rows, err %v; want at most the limit", len(other), err)
	}
}

func contractModelUnknownKind(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	if _, _, err := r.Live(ctx, "other"); !errors.Is(err, core.ErrModelKindUnknown) {
		t.Errorf("Live: err = %v, want ErrModelKindUnknown", err)
	}
	if _, err := r.Publish(ctx, "other", []byte(modelDocA), "h", "by", "why"); !errors.Is(err, core.ErrModelKindUnknown) {
		t.Errorf("Publish: err = %v, want ErrModelKindUnknown", err)
	}
	if err := r.Point(ctx, "other", 1, "why"); !errors.Is(err, core.ErrModelKindUnknown) {
		t.Errorf("Point: err = %v, want ErrModelKindUnknown", err)
	}
	if _, err := r.List(ctx, "other", 1); !errors.Is(err, core.ErrModelKindUnknown) {
		t.Errorf("List: err = %v, want ErrModelKindUnknown", err)
	}
	if err := r.Unpin(ctx, "other", "why"); !errors.Is(err, core.ErrModelKindUnknown) {
		t.Errorf("Unpin: err = %v, want ErrModelKindUnknown", err)
	}
	if _, err := r.Versions(ctx, "other"); !errors.Is(err, core.ErrModelKindUnknown) {
		t.Errorf("Recent: err = %v, want ErrModelKindUnknown", err)
	}
}
