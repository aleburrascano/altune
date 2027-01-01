package contracttest

import (
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	"context"
	"testing"
)

func LiveCatalogContract(t *testing.T, newCatalog func(t *testing.T) ports.LiveCatalog) {
	t.Helper()
	contracts := map[string]func(*testing.T, ports.LiveCatalog){
		"the answer names the query it was asked":                contractLiveCatalogNamesTheQuery,
		"every item has a kind, a title and a source with an id": contractLiveCatalogItemsAreComplete,
		"a cancelled request is an error, not an empty answer":   contractLiveCatalogRefusesACancelledRequest,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newCatalog(t)) })
	}
}

func contractQuery(t *testing.T) find.Query {
	t.Helper()
	query, err := find.NewQuery("sombr")
	if err != nil {
		t.Fatalf("NewQuery: %v", err)
	}
	return query
}

func contractLiveCatalogNamesTheQuery(t *testing.T, catalog ports.LiveCatalog) {
	query := contractQuery(t)

	answer, err := catalog.Search(t.Context(), query)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if answer.Query.Text() != "sombr" {
		t.Errorf("answer.Query = %q, want sombr", answer.Query.Text())
	}
}

func contractLiveCatalogItemsAreComplete(t *testing.T, catalog ports.LiveCatalog) {
	query := contractQuery(t)

	answer, err := catalog.Search(t.Context(), query)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(answer.Items) == 0 {
		t.Fatal("the answer holds no item, so nothing was checked")
	}
	for i, item := range answer.Items {
		if item.Kind == 0 || item.Title == "" || item.Source.Provider == "" || item.Source.ExternalID == "" {
			t.Errorf("item %d = %+v, want a kind, a title and a source with a provider and an id", i, item)
		}
	}
}

func contractLiveCatalogRefusesACancelledRequest(t *testing.T, catalog ports.LiveCatalog) {
	query := contractQuery(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := catalog.Search(ctx, query)

	if err == nil {
		t.Error("Search on a cancelled request returned no error")
	}
}
