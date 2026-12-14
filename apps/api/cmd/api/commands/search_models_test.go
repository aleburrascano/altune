package commands_test

import (
	"altune/api/cmd/api/commands"
	"altune/api/search"
	"altune/api/search/searchtest"
	"bytes"
	"strings"
	"testing"
)

func publishedModels(t *testing.T) *searchtest.ModelRegistry {
	t.Helper()
	registry := &searchtest.ModelRegistry{}
	publish := func(kind search.ModelKind, by, reason string) {
		if _, err := registry.Publish(t.Context(), kind, []byte(`{"version":1}`), "hash", by, reason); err != nil {
			t.Fatalf("Publish: %v", err)
		}
	}
	publish(search.ModelKindSameItem, "cmd", "first model")
	publish(search.ModelKindSameItem, "refit", "adopted: worse on none, scored on 12 taps newer than the live model's training")
	publish(search.ModelKindVotes, "refit", "baseline: the live model had no training cutoff")
	return registry
}

func runModels(t *testing.T, registry search.ModelRegistry, req commands.SearchModelsRequest) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := commands.RunSearchModelsOn(t.Context(), registry, req, &out)
	return out.String(), err
}

func TestSearchModels_ListsEachKindNewestFirstWithItsAuthorGateSummaryAndLiveMarker(t *testing.T) {
	registry := publishedModels(t)

	out, err := runModels(t, registry, commands.SearchModelsRequest{Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	for _, want := range []string{"sameitem", "votes", "id", "created_at", "created_by", "gate summary", "refit", "adopted: worse on none", "baseline: the live model", "live"} {
		if !strings.Contains(out, want) {
			t.Errorf("the listing lacks %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "adopted: worse on none") > strings.Index(out, "first model") {
		t.Errorf("the newest sameitem version is not listed first:\n%s", out)
	}
}

func TestSearchModels_ListsOneKindWhenAsked(t *testing.T) {
	out, err := runModels(t, publishedModels(t), commands.SearchModelsRequest{Kind: "votes", Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if strings.Contains(out, "sameitem") || !strings.Contains(out, "votes") {
		t.Errorf("the listing is not only the votes kind:\n%s", out)
	}
}

func TestSearchModels_PointingBackMovesTheLiveMarkerAndKeepsEveryVersion(t *testing.T) {
	registry := publishedModels(t)

	out, err := runModels(t, registry, commands.SearchModelsRequest{Kind: "sameitem", Point: 1, Reason: "the refit ranked worse in use"})
	if err != nil {
		t.Fatalf("point: %v", err)
	}

	live, ok, err := registry.Live(t.Context(), search.ModelKindSameItem)
	if err != nil || !ok || live.ID != 1 {
		t.Fatalf("live = %+v ok %v err %v, want version 1", live, ok, err)
	}
	if !strings.Contains(out, "sameitem now points at version 1") {
		t.Errorf("the command did not say what moved:\n%s", out)
	}
	versions, err := registry.List(t.Context(), search.ModelKindSameItem, 10)
	if err != nil || len(versions) != 2 {
		t.Errorf("versions = %v err %v, want both kept", versions, err)
	}
}

func TestSearchModels_ARollbackPinsTheKindAndUnpinLetsARefitPublishAgain(t *testing.T) {
	registry := publishedModels(t)
	if _, err := runModels(t, registry, commands.SearchModelsRequest{Kind: "sameitem", Point: 1, Reason: "the refit ranked worse in use"}); err != nil {
		t.Fatalf("point: %v", err)
	}

	listed, err := runModels(t, registry, commands.SearchModelsRequest{Kind: "sameitem", Limit: 10})
	if err != nil || !strings.Contains(listed, "pinned") {
		t.Fatalf("the listing does not show the pin (err %v):\n%s", err, listed)
	}
	if _, err := registry.Publish(t.Context(), search.ModelKindSameItem, []byte(`{"version":1}`), "hash", "refit", "adopted"); err == nil || !strings.Contains(err.Error(), "pinned") {
		t.Fatalf("a refit publish while pinned: err = %v, want a refusal naming the pin", err)
	}
	if _, err := runModels(t, registry, commands.SearchModelsRequest{Kind: "sameitem", Unpin: true, Reason: "refit may run again"}); err != nil {
		t.Fatalf("unpin: %v", err)
	}
	if _, err := registry.Publish(t.Context(), search.ModelKindSameItem, []byte(`{"version":1}`), "hash", "refit", "adopted"); err != nil {
		t.Errorf("a refit publish after unpin: %v", err)
	}
}

func TestSearchModels_UnpinNeedsAKindAndAReason(t *testing.T) {
	for name, req := range map[string]commands.SearchModelsRequest{
		"no kind":   {Unpin: true, Reason: "why", Limit: 10},
		"no reason": {Unpin: true, Kind: "votes", Limit: 10},
		"a point":   {Unpin: true, Kind: "votes", Reason: "why", Point: 3, Limit: 10},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := runModels(t, publishedModels(t), req); err == nil {
				t.Fatal("the command accepted the request")
			}
		})
	}
}

func TestSearchModels_RefusesWhatItCouldMisreadAndChangesNothing(t *testing.T) {
	tests := map[string]commands.SearchModelsRequest{
		"a point without a kind":             {Point: 1, Reason: "why", Limit: 10},
		"a point without a reason":           {Kind: "votes", Point: 3, Limit: 10},
		"a reason without a point":           {Reason: "why", Limit: 10},
		"an unknown kind":                    {Kind: "other", Limit: 10},
		"a point at a version of other kind": {Kind: "sameitem", Point: 3, Reason: "why", Limit: 10},
		"a point at a version nobody made":   {Kind: "sameitem", Point: 99, Reason: "why", Limit: 10},
		"a limit of zero":                    {Limit: 0},
	}
	for name, req := range tests {
		t.Run(name, func(t *testing.T) {
			registry := publishedModels(t)

			if _, err := runModels(t, registry, req); err == nil {
				t.Fatal("the command accepted the request")
			}

			live, _, err := registry.Live(t.Context(), search.ModelKindSameItem)
			if err != nil || live.ID != 2 {
				t.Errorf("live sameitem = %d (err %v), want it left at 2", live.ID, err)
			}
		})
	}
}

func TestSearchModels_AKindWithNoVersionSaysTheEmbeddedModelIsServed(t *testing.T) {
	out, err := runModels(t, &searchtest.ModelRegistry{}, commands.SearchModelsRequest{Kind: "votes", Limit: 5})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if !strings.Contains(out, "embedded model is served") {
		t.Errorf("the listing does not say what is served:\n%s", out)
	}
}
