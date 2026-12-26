package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"slices"
	"testing"
	"time"
)

const storeAppleArtist store.AppleArtistID = "271256"

func appearanceCandidates() []store.AppearanceCandidate {
	return []store.AppearanceCandidate{
		{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum},
		{Collection: "1017053934", Title: "DS2 (Deluxe)", Lead: "Future", Release: core.RecordTypeAlbum},
		{Collection: "399911435", Title: "Deuces Remix", Lead: "Chris Brown", Release: core.RecordTypeEP},
	}
}

func harderThanEverHit(t *testing.T) artist.AlbumHit {
	t.Helper()
	id, err := album.NewID("MPREb_harderEver1")
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	return artist.AlbumHit{
		ID: id, URL: "https://music.youtube.com/browse/MPREb_harderEver1", Title: "Harder Than Ever", Artists: []string{"Lil Baby", "Drake"},
		Release: core.RecordTypeAlbum, Year: 2018, Image: "https://lh3.googleusercontent.com/harder", Explicit: true,
	}
}

func mustLinkAppearance(t *testing.T, f ports.StoreFacts, collection store.AppleCollectionID, outcome artist.AppearanceOutcome, hit artist.AlbumHit, at time.Time) {
	t.Helper()
	link, err := artist.NewAppearanceLink(outcome, hit)
	if err != nil {
		t.Fatalf("NewAppearanceLink: %v", err)
	}
	if err := f.SaveAppearanceLink(t.Context(), storeChannel, collection, link, at); err != nil {
		t.Fatalf("SaveAppearanceLink: %v", err)
	}
}

func mustSaveAppearances(t *testing.T, f ports.StoreFacts, candidates []store.AppearanceCandidate, at time.Time) {
	t.Helper()
	if err := f.SaveAppearances(t.Context(), storeChannel, candidates, at); err != nil {
		t.Fatalf("SaveAppearances: %v", err)
	}
}

func mustAppearances(t *testing.T, f ports.StoreFacts) artist.Appearances {
	t.Helper()
	got, err := f.Appearances(t.Context(), storeChannel)
	if err != nil {
		t.Fatalf("Appearances: %v", err)
	}
	return got
}

func storedCandidates(stored store.Stored) []store.AppearanceCandidate {
	out := make([]store.AppearanceCandidate, len(stored.Appearances.Candidates))
	for i, c := range stored.Appearances.Candidates {
		out[i] = c.Candidate
	}
	return out
}

func candidateAt(t *testing.T, stored store.Stored, i int) store.StoredAppearance {
	t.Helper()
	if len(stored.Appearances.Candidates) <= i {
		t.Fatalf("candidates = %+v, want at least %d", stored.Appearances.Candidates, i+1)
	}
	return stored.Appearances.Candidates[i]
}

func checkedAt(f store.Fetched) time.Time {
	at, _ := f.At()
	return at
}

func linkedArtistWithApple(t *testing.T, f SeededStoreFacts) {
	t.Helper()
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	if err := f.SaveArtist(t.Context(), store.Artist{MusicBrainz: StoreArtist, Name: "Drake", Apple: storeAppleArtist}, storeNow); err != nil {
		t.Fatalf("SaveArtist: %v", err)
	}
}

func contractAppleArtistFollowsTheLatestSave(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	appleAfter := func(apple store.AppleArtistID) store.AppleArtistID {
		t.Helper()
		if err := f.SaveArtist(t.Context(), store.Artist{MusicBrainz: StoreArtist, Name: "Drake", Apple: apple}, storeNow); err != nil {
			t.Fatalf("SaveArtist: %v", err)
		}
		return mustStored(t, f, storeArtistKey).Appearances.Apple
	}

	appleAfter("271256")
	second := appleAfter("1276656483")
	none := appleAfter("")

	if second != "1276656483" || none != "" {
		t.Errorf("Apple artist after a new id = %q, after none = %q; want 1276656483 and none", second, none)
	}
}

func contractAppearancesSaved(t *testing.T, f SeededStoreFacts) {
	linkedArtistWithApple(t, f)
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)

	stored := mustStored(t, f, storeArtistKey)

	if stored.Appearances.Apple != storeAppleArtist || !checkedAt(stored.Appearances.Checked).Equal(storeNow) {
		t.Errorf("appearances = %+v, want Apple artist 271256, checked at the save time", stored.Appearances)
	}
	if !slices.Equal(storedCandidates(stored), appearanceCandidates()) {
		t.Errorf("candidates = %+v, want the three in the order saved", storedCandidates(stored))
	}
	for _, c := range stored.Appearances.Candidates {
		if _, ok := c.Checked.At(); ok || c.Linked {
			t.Errorf("candidate = %+v, want pending", c)
		}
	}
}

func contractAppearanceLinked(t *testing.T, f SeededStoreFacts) {
	linkedArtistWithApple(t, f)
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	mustLinkAppearance(t, f, "1384782173", artist.AppearanceLinked, harderThanEverHit(t), storeNow.Add(time.Minute))

	got := mustAppearances(t, f)
	stored := mustStored(t, f, storeArtistKey)

	want := harderThanEverHit(t)
	if len(got.Linked) != 1 || got.Linked[0].ID != want.ID || got.Linked[0].URL != want.URL || got.Linked[0].Title != want.Title ||
		!slices.Equal(got.Linked[0].Artists, want.Artists) || got.Linked[0].Year != 2018 || got.Linked[0].Image != want.Image || !got.Linked[0].Explicit {
		t.Errorf("linked = %+v, want %+v", got.Linked, want)
	}
	if !checkedAt(got.Checked).Equal(storeNow) {
		t.Errorf("checked = %v, want the time the set was saved", got.Checked)
	}
	first := candidateAt(t, stored, 0)
	if !first.Linked || !checkedAt(first.Checked).Equal(storeNow.Add(time.Minute)) {
		t.Errorf("candidate = %+v, want linked at the link time", first)
	}
}

func contractAppearanceLinkedKeepsItsReleaseType(t *testing.T, f SeededStoreFacts) {
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	hit := harderThanEverHit(t)
	hit.Release = core.RecordTypeEP
	mustLinkAppearance(t, f, "1384782173", artist.AppearanceLinked, hit, storeNow)

	got := mustAppearances(t, f)

	if len(got.Linked) != 1 || got.Linked[0].Release != core.RecordTypeEP {
		t.Errorf("linked = %+v, want the one album read back as an EP", got.Linked)
	}
}

func contractAppearanceNone(t *testing.T, f SeededStoreFacts) {
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	mustLinkAppearance(t, f, "1017053934", artist.AppearanceNone, artist.AlbumHit{}, storeNow)
	mustLinkAppearance(t, f, "399911435", artist.AppearanceAmbiguous, artist.AlbumHit{}, storeNow)

	if got := mustAppearances(t, f); len(got.Linked) != 0 || !fetchedAt(got.Checked) {
		t.Errorf("appearances = %+v, want the set checked and nothing shown", got)
	}
}

func contractAppearanceNoneIsChecked(t *testing.T, f SeededStoreFacts) {
	linkedArtistWithApple(t, f)
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	mustLinkAppearance(t, f, "1017053934", artist.AppearanceNone, artist.AlbumHit{}, storeNow)

	second := candidateAt(t, mustStored(t, f, storeArtistKey), 1)

	if second.Linked || !checkedAt(second.Checked).Equal(storeNow) {
		t.Errorf("candidate = %+v, want checked and not linked", second)
	}
}

func contractAppearancesResaved(t *testing.T, f SeededStoreFacts) {
	linkedArtistWithApple(t, f)
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	mustLinkAppearance(t, f, "1384782173", artist.AppearanceLinked, harderThanEverHit(t), storeNow)
	mustLinkAppearance(t, f, "399911435", artist.AppearanceNone, artist.AlbumHit{}, storeNow)
	later := storeNow.Add(store.FactsLast)
	changed := store.AppearanceCandidate{Collection: "399911435", Title: "Deuces Remix", Lead: "Chris Brown", Release: core.RecordTypeSingle}
	mustSaveAppearances(t, f, []store.AppearanceCandidate{changed, appearanceCandidates()[0]}, later)

	stored := mustStored(t, f, storeArtistKey)
	got := mustAppearances(t, f)

	if want := []store.AppearanceCandidate{changed, appearanceCandidates()[0]}; !slices.Equal(storedCandidates(stored), want) {
		t.Errorf("candidates = %+v, want %+v: the new set in its order", storedCandidates(stored), want)
	}
	if c := stored.Appearances.Candidates; len(c) != 2 || fetchedAt(c[0].Checked) || !c[1].Linked {
		t.Errorf("candidates = %+v, want the changed one pending again and the unchanged link kept", c)
	}
	if len(got.Linked) != 1 || got.Linked[0].Title != "Harder Than Ever" || !checkedAt(got.Checked).Equal(later) {
		t.Errorf("appearances = %+v, want the kept link, checked again", got)
	}
}

func fetchedAt(f store.Fetched) bool {
	_, ok := f.At()
	return ok
}

func contractAppearancesEmpty(t *testing.T, f SeededStoreFacts) {
	linkedArtistWithApple(t, f)
	mustSaveAppearances(t, f, nil, storeNow)

	stored := mustStored(t, f, storeArtistKey)

	if !checkedAt(stored.Appearances.Checked).Equal(storeNow) || len(stored.Appearances.Candidates) != 0 {
		t.Errorf("appearances = %+v, want checked with no candidate", stored.Appearances)
	}
	if got := mustAppearances(t, f); !checkedAt(got.Checked).Equal(storeNow) || len(got.Linked) != 0 {
		t.Errorf("page appearances = %+v, want checked with nothing linked", got)
	}
}

func contractAppearancesUnknown(t *testing.T, f SeededStoreFacts) {
	linkedArtistWithApple(t, f)

	stored := mustStored(t, f, storeArtistKey)
	got := mustAppearances(t, f)

	if fetchedAt(stored.Appearances.Checked) || len(stored.Appearances.Candidates) != 0 || fetchedAt(got.Checked) || len(got.Linked) != 0 {
		t.Errorf("stored = %+v, page = %+v; want nothing checked", stored.Appearances, got)
	}
	if stored.Appearances.Apple != storeAppleArtist {
		t.Errorf("apple = %q, want the artist's Apple id", stored.Appearances.Apple)
	}
}

const appearanceSecondCheck = 2 * time.Minute

func contractAppearancesReadEveryCandidateWithItsCheck(t *testing.T, f SeededStoreFacts) {
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	mustLinkAppearance(t, f, "1384782173", artist.AppearanceLinked, harderThanEverHit(t), storeNow.Add(time.Minute))
	mustLinkAppearance(t, f, "1017053934", artist.AppearanceNone, artist.AlbumHit{}, storeNow.Add(appearanceSecondCheck))

	got := mustAppearances(t, f).Candidates

	if len(got) != 3 || got[0].Candidate != appearanceCandidates()[0] || got[1].Candidate != appearanceCandidates()[1] || got[2].Candidate != appearanceCandidates()[2] {
		t.Fatalf("candidates = %+v, want the three in the order saved", got)
	}
	if !got[0].Linked || !checkedAt(got[0].Checked).Equal(storeNow.Add(time.Minute)) {
		t.Errorf("first = %+v, want linked at the link time", got[0])
	}
	if got[1].Linked || !checkedAt(got[1].Checked).Equal(storeNow.Add(appearanceSecondCheck)) {
		t.Errorf("second = %+v, want checked as none at its time", got[1])
	}
	if got[2].Linked || fetchedAt(got[2].Checked) {
		t.Errorf("third = %+v, want pending", got[2])
	}
}

func contractAppearanceFailed(t *testing.T, f SeededStoreFacts) {
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	mustLinkAppearance(t, f, "1384782173", artist.AppearanceFailed, artist.AlbumHit{}, storeNow.Add(time.Minute))

	got := mustAppearances(t, f)

	if len(got.Linked) != 0 || len(got.Candidates) != 3 || got.Candidates[0].Linked || !checkedAt(got.Candidates[0].Checked).Equal(storeNow.Add(time.Minute)) {
		t.Errorf("appearances = %+v, want the failed candidate checked, not linked and not shown", got)
	}
}

func contractAppearanceOfAnotherChannel(t *testing.T, f SeededStoreFacts) {
	mustSaveAppearances(t, f, appearanceCandidates(), storeNow)
	mustLinkAppearance(t, f, "1384782173", artist.AppearanceLinked, harderThanEverHit(t), storeNow)

	got, err := f.Appearances(t.Context(), "UCW2SLxltqPa553qretr4_-Q")

	if err != nil || fetchedAt(got.Checked) || len(got.Linked) != 0 {
		t.Errorf("Appearances = %+v, %v; want nothing for another channel", got, err)
	}
}
