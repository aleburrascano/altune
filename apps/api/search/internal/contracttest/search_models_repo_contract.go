package contracttest

import (
	"altune/api/search/internal/domain"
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
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRegistry(t)) })
	}
}

func publishModel(t *testing.T, r ModelRegistryUnderTest, kind domain.ModelKind, doc string) domain.ModelID {
	t.Helper()
	id, err := r.Publish(t.Context(), kind, []byte(doc), "hash", "contract-test", "contract")
	if err != nil {
		t.Fatalf("Publish %s: %v", kind, err)
	}
	return id
}

func requireLive(t *testing.T, r ModelRegistryUnderTest, kind domain.ModelKind, wantID domain.ModelID, wantDoc string) {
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
	_, ok, err := r.Live(t.Context(), domain.ModelKindSameItem)
	if err != nil || ok {
		t.Fatalf("Live on an empty registry = ok %v, err %v; want absent and no error", ok, err)
	}
}

func contractModelPublishGoesLive(t *testing.T, r ModelRegistryUnderTest) {
	id := publishModel(t, r, domain.ModelKindVotes, modelDocA)
	requireLive(t, r, domain.ModelKindVotes, id, modelDocA)
}

func contractModelPublishKeepsHistory(t *testing.T, r ModelRegistryUnderTest) {
	first := publishModel(t, r, domain.ModelKindSameItem, modelDocA)
	second := publishModel(t, r, domain.ModelKindSameItem, modelDocB)
	if first == second {
		t.Fatalf("two publishes returned the same id %d", first)
	}
	requireLive(t, r, domain.ModelKindSameItem, second, modelDocB)
	if err := r.Point(t.Context(), domain.ModelKindSameItem, first, "check it is kept"); err != nil {
		t.Fatalf("the first version was not kept: %v", err)
	}
}

func contractModelRollback(t *testing.T, r ModelRegistryUnderTest) {
	first := publishModel(t, r, domain.ModelKindSameItem, modelDocA)
	publishModel(t, r, domain.ModelKindSameItem, modelDocB)
	if err := r.Point(t.Context(), domain.ModelKindSameItem, first, "rollback"); err != nil {
		t.Fatalf("Point: %v", err)
	}
	requireLive(t, r, domain.ModelKindSameItem, first, modelDocA)
}

func contractModelKindsApart(t *testing.T, r ModelRegistryUnderTest) {
	same := publishModel(t, r, domain.ModelKindSameItem, modelDocA)
	votes := publishModel(t, r, domain.ModelKindVotes, modelDocB)
	requireLive(t, r, domain.ModelKindSameItem, same, modelDocA)
	requireLive(t, r, domain.ModelKindVotes, votes, modelDocB)
}

func contractModelPointRefused(t *testing.T, r ModelRegistryUnderTest) {
	same := publishModel(t, r, domain.ModelKindSameItem, modelDocA)
	votes := publishModel(t, r, domain.ModelKindVotes, modelDocB)
	for name, tc := range map[string]struct {
		kind domain.ModelKind
		id   domain.ModelID
	}{
		"an id nobody published":    {domain.ModelKindSameItem, votes + same + 1000},
		"an id of the other kind":   {domain.ModelKindSameItem, votes},
		"an id below every version": {domain.ModelKindVotes, 0},
	} {
		if err := r.Point(t.Context(), tc.kind, tc.id, "x"); !errors.Is(err, domain.ErrModelNotFound) {
			t.Errorf("Point %s: err = %v, want ErrModelNotFound", name, err)
		}
	}
	requireLive(t, r, domain.ModelKindSameItem, same, modelDocA)
	requireLive(t, r, domain.ModelKindVotes, votes, modelDocB)
}

func contractModelPublishRefused(t *testing.T, r ModelRegistryUnderTest) {
	id := publishModel(t, r, domain.ModelKindVotes, modelDocA)
	ctx := t.Context()
	for name, tc := range map[string]struct{ doc, hash, by, why string }{
		"a document that is not JSON": {`{`, "h", "by", "why"},
		"a document that is an array": {`[1]`, "h", "by", "why"},
		"an empty document":           {``, "h", "by", "why"},
		"no training data hash":       {modelDocB, "", "by", "why"},
		"no author":                   {modelDocB, "h", "", "why"},
		"no reason":                   {modelDocB, "h", "by", ""},
	} {
		if _, err := r.Publish(ctx, domain.ModelKindVotes, []byte(tc.doc), tc.hash, tc.by, tc.why); !errors.Is(err, domain.ErrModelInvalid) {
			t.Errorf("Publish with %s: err = %v, want ErrModelInvalid", name, err)
		}
	}
	if err := r.Point(ctx, domain.ModelKindVotes, id, ""); !errors.Is(err, domain.ErrModelInvalid) {
		t.Errorf("Point without a reason: err = %v, want ErrModelInvalid", err)
	}
	requireLive(t, r, domain.ModelKindVotes, id, modelDocA)
}

func contractModelListing(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	first := publishModel(t, r, domain.ModelKindSameItem, modelDocA)
	second, err := r.Publish(ctx, domain.ModelKindSameItem, []byte(modelDocB), "hash-b", "refit", "adopted: worse on none")
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	publishModel(t, r, domain.ModelKindVotes, modelDocA)
	listing, err := r.List(ctx, domain.ModelKindSameItem, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(listing) != 2 || listing[0].ID != second || listing[1].ID != first {
		t.Fatalf("List ids = %v, want [%d %d] and none of the other kind", listing, second, first)
	}
	newest := listing[0]
	if !newest.Live || listing[1].Live {
		t.Errorf("live markers = %v %v, want the newest only", newest.Live, listing[1].Live)
	}
	if newest.CreatedBy != "refit" || newest.Reason != "adopted: worse on none" || newest.TrainingDataHash != "hash-b" || newest.CreatedAt.IsZero() {
		t.Errorf("listing row = %+v, want the author, reason, hash and a creation time as published", newest)
	}
	if err := r.Point(ctx, domain.ModelKindSameItem, first, "rollback"); err != nil {
		t.Fatalf("Point: %v", err)
	}
	listing, err = r.List(ctx, domain.ModelKindSameItem, 10)
	if err != nil || !listing[1].Live || listing[0].Live {
		t.Errorf("after a rollback the live marker = %v %v (err %v), want the first version only", listing[0].Live, listing[1].Live, err)
	}
}

func contractModelListingBounds(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	publishModel(t, r, domain.ModelKindVotes, modelDocA)
	publishModel(t, r, domain.ModelKindVotes, modelDocB)
	listing, err := r.List(ctx, domain.ModelKindVotes, 1)
	if err != nil || len(listing) != 1 {
		t.Fatalf("List with limit 1 = %d rows, err %v; want one", len(listing), err)
	}
	for _, limit := range []int{0, -1, domain.MaxModelListing + 1} {
		if _, err := r.List(ctx, domain.ModelKindVotes, limit); !errors.Is(err, domain.ErrListingLimit) {
			t.Errorf("List with limit %d: err = %v, want ErrListingLimit", limit, err)
		}
	}
	other, err := r.List(ctx, domain.ModelKindSameItem, 5)
	if err != nil || len(other) > 5 {
		t.Errorf("List of the other kind = %d rows, err %v; want at most the limit", len(other), err)
	}
}

func contractModelUnknownKind(t *testing.T, r ModelRegistryUnderTest) {
	ctx := t.Context()
	if _, _, err := r.Live(ctx, "other"); !errors.Is(err, domain.ErrModelKindUnknown) {
		t.Errorf("Live: err = %v, want ErrModelKindUnknown", err)
	}
	if _, err := r.Publish(ctx, "other", []byte(modelDocA), "h", "by", "why"); !errors.Is(err, domain.ErrModelKindUnknown) {
		t.Errorf("Publish: err = %v, want ErrModelKindUnknown", err)
	}
	if err := r.Point(ctx, "other", 1, "why"); !errors.Is(err, domain.ErrModelKindUnknown) {
		t.Errorf("Point: err = %v, want ErrModelKindUnknown", err)
	}
	if _, err := r.List(ctx, "other", 1); !errors.Is(err, domain.ErrModelKindUnknown) {
		t.Errorf("List: err = %v, want ErrModelKindUnknown", err)
	}
}
