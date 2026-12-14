package contracttest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"reflect"
	"testing"
	"time"
)

type TrainingStoreUnderTest interface {
	ports.TrainingStore
	NewSearch(t *testing.T) domain.SearchID
	EraseSearch(t *testing.T, id domain.SearchID)
}

func TrainingStoreContract(t *testing.T, newStore func(t *testing.T) TrainingStoreUnderTest) {
	t.Helper()
	contracts := map[string]func(*testing.T, TrainingStoreUnderTest){
		"a stored record reads back whole":                          contractTrainingRoundTrip,
		"a record stored twice is kept once":                        contractTrainingIdempotent,
		"a tap and a refusal of one result in one search both stay": contractTrainingLabelsApart,
		"a record without a label, signature or group is refused":   contractTrainingRefusesBad,
		"a stored page reads back and its seed is captured":         contractTrainingPages,
		"a record of an erased search is not stored":                contractTrainingErasedSearch,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newStore(t)) })
	}
}

func trainingRecord(search domain.SearchID, label domain.TrainingLabel, signature string) domain.TrainingRecord {
	track := memory.TrackFrom(domain.ProviderDeezer, "d1", "First Light", "Ada")
	return domain.TrainingRecord{
		SearchID:  search,
		Label:     label,
		Kind:      "track",
		Signature: signature,
		Position:  2,
		At:        time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC),
		Group:     "group-1",
		Providers: [][]domain.SearchResult{{track}},
		Relevance: domain.Relevance{"deezer|d1": 0.75},
		Facts:     map[string]domain.ItemFacts{"deezer:d1": {ISRCs: []string{"USRC17607839"}}},
	}
}

func contractTrainingRoundTrip(t *testing.T, s TrainingStoreUnderTest) {
	ctx := t.Context()
	want := trainingRecord(s.NewSearch(t), domain.TrainingLabelTap, "track|first light|ada")
	if err := s.AddRecords(ctx, []domain.TrainingRecord{want}); err != nil {
		t.Fatalf("AddRecords: %v", err)
	}
	got, err := s.Records(ctx)
	if err != nil {
		t.Fatalf("Records: %v", err)
	}
	var found *domain.TrainingRecord
	for i := range got {
		if got[i].SearchID == want.SearchID {
			found = &got[i]
		}
	}
	if found == nil {
		t.Fatalf("records = %d rows, none for the search just stored", len(got))
	}
	if found.Signature != want.Signature || found.Label != want.Label || found.Kind != want.Kind || found.Position != want.Position || !found.At.Equal(want.At) || found.Group != want.Group {
		t.Errorf("record = %+v, want the fields as stored", *found)
	}
	if !reflect.DeepEqual(found.Relevance, want.Relevance) || !reflect.DeepEqual(found.Facts, want.Facts) {
		t.Errorf("relevance %v facts %v, want %v and %v", found.Relevance, found.Facts, want.Relevance, want.Facts)
	}
	if len(found.Providers) != 1 || len(found.Providers[0]) != 1 || found.Providers[0][0].Title != "First Light" || len(found.Providers[0][0].Sources) == 0 {
		t.Errorf("providers = %+v, want the raw items as stored", found.Providers)
	}
}

func contractTrainingIdempotent(t *testing.T, s TrainingStoreUnderTest) {
	ctx := t.Context()
	rec := trainingRecord(s.NewSearch(t), domain.TrainingLabelTap, "track|a|b")
	for range 2 {
		if err := s.AddRecords(ctx, []domain.TrainingRecord{rec}); err != nil {
			t.Fatalf("AddRecords: %v", err)
		}
	}
	keys, err := s.CapturedKeys(ctx)
	if err != nil || !keys[rec.Key()] {
		t.Fatalf("CapturedKeys has the key = %v (err %v), want true", keys[rec.Key()], err)
	}
	all, err := s.Records(ctx)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, r := range all {
		if r.SearchID == rec.SearchID {
			count++
		}
	}
	if count != 1 {
		t.Errorf("rows for the search = %d, want 1", count)
	}
}

func contractTrainingLabelsApart(t *testing.T, s TrainingStoreUnderTest) {
	ctx := t.Context()
	tap := trainingRecord(s.NewSearch(t), domain.TrainingLabelTap, "track|a|b")
	refusal := tap
	refusal.Label = domain.TrainingLabelRefusal
	if err := s.AddRecords(ctx, []domain.TrainingRecord{tap, refusal}); err != nil {
		t.Fatalf("AddRecords: %v", err)
	}
	keys, err := s.CapturedKeys(ctx)
	if err != nil || !keys[tap.Key()] || !keys[refusal.Key()] {
		t.Errorf("keys = %v (err %v), want both labels kept", keys, err)
	}
}

func contractTrainingRefusesBad(t *testing.T, s TrainingStoreUnderTest) {
	ctx := t.Context()
	search := s.NewSearch(t)
	for name, rec := range map[string]domain.TrainingRecord{
		"no label":     trainingRecord(search, "", "track|a|b"),
		"no signature": trainingRecord(search, domain.TrainingLabelTap, ""),
		"no group":     withoutGroup(trainingRecord(search, domain.TrainingLabelTap, "track|a|b")),
	} {
		if err := s.AddRecords(ctx, []domain.TrainingRecord{rec}); err == nil {
			t.Errorf("%s: AddRecords stored a bad record, want a refusal", name)
		}
	}
}

func contractTrainingErasedSearch(t *testing.T, s TrainingStoreUnderTest) {
	ctx := t.Context()
	erased := s.NewSearch(t)
	kept := s.NewSearch(t)
	if err := s.AddRecords(ctx, []domain.TrainingRecord{trainingRecord(kept, domain.TrainingLabelTap, "track|kept|x")}); err != nil {
		t.Fatalf("AddRecords: %v", err)
	}
	s.EraseSearch(t, erased)

	rec := trainingRecord(erased, domain.TrainingLabelTap, "track|erased|x")
	if err := s.AddRecords(ctx, []domain.TrainingRecord{rec, trainingRecord(kept, domain.TrainingLabelRefusal, "track|kept|y")}); err != nil {
		t.Fatalf("AddRecords after the erase: %v", err)
	}

	keys, err := s.CapturedKeys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if keys[rec.Key()] {
		t.Error("a record of a search that was erased first was stored, want it dropped so an erase that commits first wins")
	}
	if !keys[trainingRecord(kept, domain.TrainingLabelRefusal, "track|kept|y").Key()] {
		t.Error("a record of a search that still has its events was dropped, want it stored beside the dropped one")
	}
}

func withoutGroup(rec domain.TrainingRecord) domain.TrainingRecord {
	rec.Group = ""
	return rec
}

func samePage(got, want domain.TrainingPage) bool {
	return len(got.Listings) == 1 && got.Listings[0].Provider == domain.ProviderDeezer &&
		len(got.Listings[0].Releases) == 1 && reflect.DeepEqual(got.Facts, want.Facts)
}

func contractTrainingPages(t *testing.T, s TrainingStoreUnderTest) {
	ctx := t.Context()
	seed := "deezer:" + ids.Real().String()
	album := memory.NewResult(domain.ResultKindAlbum, "Debut")
	page := domain.TrainingPage{
		Seed:     seed,
		At:       time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC),
		Listings: []domain.ReleaseListing{{Provider: domain.ProviderDeezer, Releases: []domain.SearchResult{album}}},
		Facts:    map[string]domain.ItemFacts{"deezer:x": {UPCs: []string{"0123456789012"}}},
	}
	for range 2 {
		if err := s.AddPages(ctx, []domain.TrainingPage{page}); err != nil {
			t.Fatalf("AddPages: %v", err)
		}
	}
	seeds, err := s.CapturedSeeds(ctx)
	if err != nil || !seeds[seed] {
		t.Fatalf("CapturedSeeds has the seed = %v (err %v), want true", seeds[seed], err)
	}
	pages, err := s.Pages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, p := range pages {
		if p.Seed != seed {
			continue
		}
		count++
		if !samePage(p, page) {
			t.Errorf("page = %+v, want the listing and facts as stored", p)
		}
	}
	if count != 1 {
		t.Errorf("pages for the seed = %d, want 1", count)
	}
	if err := s.AddPages(ctx, []domain.TrainingPage{{}}); err == nil {
		t.Error("AddPages stored a page with no seed, want a refusal")
	}
}
