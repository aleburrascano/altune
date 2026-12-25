package wikidata_test

import (
	"altune/api/search/internal/adapters/wikidata"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core/store"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func pagesServer(t *testing.T, status int) *wikidata.Pages {
	t.Helper()
	claims := map[string][]byte{}
	for _, item := range []string{"Q27671080", "Q19667992"} {
		body, err := os.ReadFile("testdata/claims_" + item + ".json")
		if err != nil {
			t.Fatal(err)
		}
		claims[item] = body
	}
	claims["Q42"] = []byte(`{"claims":{"P2373":[{"mainsnak":{"datavalue":{"value":"Douglas adams/notes"}}},{"mainsnak":{"datavalue":{"value":"Douglas-adams"}}}]}}`)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/w/api.php" || q.Get("action") != "wbgetclaims" || q.Get("property") != "P2373" {
			t.Errorf("asked %s, want the P2373 claims of one item", r.URL)
		}
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		body, ok := claims[q.Get("entity")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	pages, err := wikidata.NewPages(contracttest.NewClient(server.URL), testUserAgent)
	if err != nil {
		t.Fatalf("NewPages: %v", err)
	}
	return pages
}

const testUserAgent = "altune-test/1.0 ( tests@example.com )"

func TestNewPages_RefusesAMissingClientOrUserAgent(t *testing.T) {
	if _, err := wikidata.NewPages(nil, testUserAgent); !errors.Is(err, wikidata.ErrClientRequired) {
		t.Errorf("no client: err = %v, want a client required", err)
	}
	if _, err := wikidata.NewPages(contracttest.NewClient("http://127.0.0.1"), ""); !errors.Is(err, wikidata.ErrUserAgentRequired) {
		t.Errorf("no user agent: err = %v, want a user agent required", err)
	}
}

func TestPages_AskWithTheUserAgentTheyAreGiven(t *testing.T) {
	agents := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agents <- r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"claims":{}}`))
	}))
	t.Cleanup(server.Close)
	pages, err := wikidata.NewPages(contracttest.NewClient(server.URL), testUserAgent)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := pages.GeniusPageOf(t.Context(), "Q42"); err != nil {
		t.Fatalf("GeniusPageOf: %v", err)
	}

	if len(agents) != 1 {
		t.Fatalf("calls = %d, want one", len(agents))
	}
	if agent := <-agents; agent != testUserAgent {
		t.Errorf("user agent = %q, want %q, as Wikimedia asks of every client", agent, testUserAgent)
	}
}

func TestPages_GeniusPageOfReadsTheItemsGeniusArtistID(t *testing.T) {
	page, err := pagesServer(t, http.StatusOK).GeniusPageOf(t.Context(), "Q27671080")

	if err != nil || page != "Playboi-carti" {
		t.Errorf("GeniusPageOf = %q, %v; want Playboi-carti", page, err)
	}
}

func TestPages_AnItemWithoutAGeniusArtistIDHasNoPage(t *testing.T) {
	page, err := pagesServer(t, http.StatusOK).GeniusPageOf(t.Context(), "Q19667992")

	if err != nil || page != "" {
		t.Errorf("GeniusPageOf = %q, %v; want no page", page, err)
	}
}

func TestPages_AClaimThatIsNoGeniusPageIsPassedOver(t *testing.T) {
	page, err := pagesServer(t, http.StatusOK).GeniusPageOf(t.Context(), "Q42")

	if err != nil || page != "Douglas-adams" {
		t.Errorf("GeniusPageOf = %q, %v; want the one claim that is a page", page, err)
	}
}

func TestPages_AnItemWikidataDoesNotKnowHasNoPage(t *testing.T) {
	page, err := pagesServer(t, http.StatusNotFound).GeniusPageOf(t.Context(), "Q27671080")

	if err != nil || page != "" {
		t.Errorf("GeniusPageOf = %q, %v; want no page and no error", page, err)
	}
}

func TestPages_AFailedAnswerIsAnErrorAndATooManyRequestsARefusal(t *testing.T) {
	if _, err := pagesServer(t, http.StatusInternalServerError).GeniusPageOf(t.Context(), "Q27671080"); err == nil {
		t.Error("a 500: err = nil, want an error")
	}
	var refused *store.RefusedError
	if _, err := pagesServer(t, http.StatusTooManyRequests).GeniusPageOf(t.Context(), "Q27671080"); !errors.As(err, &refused) {
		t.Errorf("a 429: err = %v, want a refusal", err)
	}
}
