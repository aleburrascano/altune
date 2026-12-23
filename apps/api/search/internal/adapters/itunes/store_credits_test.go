package itunes_test

import (
	"altune/api/search/internal/adapters/itunes"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func creditsAt(t *testing.T, status int, answer string, seen *[]string) *itunes.StoreCredits {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = append(*seen, r.URL.Path+"?"+r.URL.RawQuery)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	credits, err := itunes.NewStoreCredits(contracttest.NewClient(srv.URL))
	if err != nil {
		t.Fatalf("NewStoreCredits: %v", err)
	}
	return credits
}

func TestStoreCredits_KeepsTheCreditsContract(t *testing.T) {
	contracttest.CreditsContract(t, func(t *testing.T) ports.Credits {
		return creditsAt(t, http.StatusOK, `{"resultCount":0,"results":[]}`, nil)
	})
}

func TestNewStoreCredits_RefusesAMissingClient(t *testing.T) {
	if _, err := itunes.NewStoreCredits(nil); !errors.Is(err, itunes.ErrStoreClientRequired) {
		t.Errorf("err = %v, want a client required", err)
	}
}

func TestStoreCredits_AnAlbumLookedUpByItsBarcodeGivesItsCopyright(t *testing.T) {
	var seen []string
	answer := `{"resultCount":1,"results":[{"wrapperType":"collection","collectionType":"Album","collectionName":"I Barely Know Her","copyright":"℗ 2025 SMB Music, under exclusive license to Warner Records Inc."}]}`
	credits := creditsAt(t, http.StatusOK, answer, &seen)

	got, err := credits.Copyright(t.Context(), "093624838741")

	if err != nil || !got.Found || got.Text != "℗ 2025 SMB Music, under exclusive license to Warner Records Inc." {
		t.Errorf("Copyright = %+v, %v; want the album's copyright", got, err)
	}
	if len(seen) != 1 || seen[0] != "/lookup?entity=album&upc=093624838741" {
		t.Errorf("requests = %v, want one album lookup by upc", seen)
	}
}

func TestStoreCredits_AForbiddenAnswerIsARefusal(t *testing.T) {
	_, err := creditsAt(t, http.StatusForbidden, "", nil).Copyright(t.Context(), "093624838741")

	var refused *store.RefusedError
	if !errors.As(err, &refused) {
		t.Errorf("err = %v, want a refusal", err)
	}
}
