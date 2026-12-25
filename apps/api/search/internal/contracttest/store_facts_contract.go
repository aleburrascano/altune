package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"context"
	"slices"
	"testing"
	"time"
)

const (
	StoreRecordingA core.MusicBrainzID = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
	StoreRecordingB core.MusicBrainzID = "b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c"
	StoreGroup      core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"
	storeWork       core.MusicBrainzID = "d1e2f3a4-b5c6-4d7e-8f9a-0b1c2d3e4f5a"
	storeComposer   core.MusicBrainzID = "e1f2a3b4-c5d6-4e7f-8a9b-0c1d2e3f4a5b"
	storeGuest      core.MusicBrainzID = "f2a3b4c5-d6e7-4f8a-9b0c-1d2e3f4a5b6c"
	storeBarcode    store.Barcode      = "602475470012"
)

var (
	storeTrackKey = store.Key{Kind: find.KindTrack, YouTube: "c-8abSPAPOU"}
	storeAlbumKey = store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}
)

type SeededStoreFacts interface {
	ports.StoreFacts
	SaveArtist(ctx context.Context, artist store.Artist, now time.Time) error
	SaveReleaseGroup(ctx context.Context, group store.ReleaseGroup, now time.Time) error
	DropReleaseGroup(id core.MusicBrainzID) error
	DropGenre(name string) error
}

func StoreFactsContract(t *testing.T, newFacts func(t *testing.T) SeededStoreFacts) {
	t.Helper()
	contracts := map[string]func(*testing.T, SeededStoreFacts){
		"a saved link is stored with its rule version and time":               contractFactsLink,
		"saving a link again replaces its members":                            contractFactsRelink,
		"a key never linked is not stored":                                    contractFactsUnknown,
		"each fetched fact of a track reads back with its fetch time":         contractFactsTrackFetched,
		"an album reads its fetched facts and its group from the mirror":      contractFactsAlbumFetched,
		"a linked album whose group the mirror holds is not missing":          contractFactsAlbumHeld,
		"a linked album whose group left the mirror is missing":               contractFactsAlbumLeft,
		"a linked artist the mirror holds is not missing, with no detail":     contractFactsArtistHeld,
		"a linked track is never missing, its recordings are details":         contractFactsTrackNeverMissing,
		"releases saved before the mirror holds the group still read back":    contractFactsReleasesFirst,
		"releases saved again replace the label and the barcode":              contractFactsReleasesAgain,
		"a compilation reads back as a compilation":                           contractFactsCompilation,
		"recall gives a linked track each recording's year, ISRCs, composers": contractFactsRecallTrack,
		"recall gives a linked track each recording's credits in order":       contractFactsRecallCredits,
		"recall gives a linked album its type, year and cover":                contractFactsRecallAlbum,
		"recall gives a none outcome without members":                         contractFactsRecallNone,
		"a cover known absent is recalled without a URL":                      contractFactsRecallNoCover,
		"recall says a live release group is live":                            contractFactsRecallLive,
		"recall says a studio release group is not live":                      contractFactsRecallNotLive,
		"a linked artist reads back its area, genres by votes and rating":     contractFactsArtist,
		"a tag whose genre left the mirror is no genre of its artist":         contractFactsArtistGenreLeft,
		"a tag whose genre left the mirror is no genre of its album":          contractFactsAlbumGenreLeft,
		"a channel never linked has no artist facts":                          contractFactsArtistUnknown,
		"a channel linked to none has its link but no artist":                 contractFactsArtistNone,
		"a linked artist the mirror lacks has its id only and is missing":     contractFactsArtistNotFetched,
		"a fetched artist reads back its Apple id, Genius page and Wikidata":  contractFactsArtistCatalogLinks,
		"a fetched artist without catalog links reads back none":              contractFactsArtistWithoutCatalogLinks,
		"a refetched artist reads back its new catalog links":                 contractFactsArtistCatalogLinksAgain,
		"a linked album reads back every fact of its release group":           contractFactsAlbum,
		"an album never linked has no album facts":                            contractFactsAlbumUnknown,
		"an album linked to none has its link but no release group":           contractFactsAlbumNone,
		"a linked album the mirror lacks has its id only and is missing":      contractFactsAlbumNotFetched,
		"a cover or copyright known absent reads back as none":                contractFactsAlbumAbsent,
		"saved appearances read back pending in order with the Apple artist":  contractAppearancesSaved,
		"a linked appearance reads back with its YouTube album":               contractAppearanceLinked,
		"an appearance linked to none or ambiguous is not shown":              contractAppearanceNone,
		"an appearance linked to none is checked and not linked":              contractAppearanceNoneIsChecked,
		"saving appearances again keeps unchanged links and drops the rest":   contractAppearancesResaved,
		"an empty set of appearances is still checked":                        contractAppearancesEmpty,
		"a channel never checked has no appearances but its Apple artist":     contractAppearancesUnknown,
		"the appearances of one channel are not another's":                    contractAppearanceOfAnotherChannel,
		"the page reads every candidate with its check":                       contractAppearancesReadEveryCandidateWithItsCheck,
		"a failed search is checked, not linked and not shown":                contractAppearanceFailed,
		"a linked appearance keeps the release type of its YouTube album":     contractAppearanceLinkedKeepsItsReleaseType,
		"an artist's Apple id is the one its latest save names, or none":      contractAppleArtistFollowsTheLatestSave,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newFacts(t)) })
	}
}

func mustSaveLink(t *testing.T, f ports.StoreFacts, key store.Key, outcome store.Outcome, members ...core.MusicBrainzID) {
	t.Helper()
	link, err := store.NewLink(outcome, members)
	if err != nil {
		t.Fatalf("NewLink: %v", err)
	}
	if err := f.SaveLink(t.Context(), key, link, storeNow); err != nil {
		t.Fatalf("SaveLink: %v", err)
	}
}

func mustStored(t *testing.T, f ports.StoreFacts, key store.Key) store.Stored {
	t.Helper()
	stored, err := f.Stored(t.Context(), key)
	if err != nil {
		t.Fatalf("Stored: %v", err)
	}
	return stored
}

func sortedMembers(link store.Link) []core.MusicBrainzID {
	members := link.Members()
	slices.Sort(members)
	return members
}

func fetchedNow(f store.Fetched) bool {
	at, ok := f.At()
	return ok && at.Equal(storeNow)
}

func contractFactsLink(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeLinked, StoreRecordingA, StoreRecordingB)

	stored := mustStored(t, f, storeTrackKey)

	if !stored.HasLink || stored.Link.Link.Outcome() != store.OutcomeLinked || stored.Link.Version != store.RuleVersion || !stored.Link.At.Equal(storeNow) {
		t.Fatalf("stored = %+v, want linked at the rule version and the save time", stored)
	}
	if !slices.Equal(sortedMembers(stored.Link.Link), []core.MusicBrainzID{StoreRecordingA, StoreRecordingB}) {
		t.Errorf("members = %v, want both recordings", stored.Link.Link.Members())
	}
}

func contractFactsRelink(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeLinked, StoreRecordingA, StoreRecordingB)
	mustSaveLink(t, f, storeTrackKey, store.OutcomeNone)

	stored := mustStored(t, f, storeTrackKey)

	if stored.Link.Link.Outcome() != store.OutcomeNone || len(stored.Link.Link.Members()) != 0 {
		t.Errorf("stored = %+v, want none with no member", stored)
	}
}

func contractFactsUnknown(t *testing.T, f SeededStoreFacts) {
	if stored := mustStored(t, f, storeTrackKey); stored.HasLink {
		t.Errorf("stored = %+v, want no link", stored)
	}
}

func storeRecording(id core.MusicBrainzID, year int) store.Recording {
	return store.Recording{
		MusicBrainz: id, Title: "back to friends", Length: music.KnownTrackLength(200), Year: year,
		ISRCs: []string{"USUG12500001"}, Rating: store.Rating{Value: 4.5, Votes: 2, Known: true},
		Tags:      []store.Tag{{Name: "indie pop", Votes: 3, Genre: true}, {Name: "sad", Votes: 1}},
		Credits:   []store.Credit{{Artist: storeComposer, Name: "sombr"}},
		Composers: []store.Composer{{Work: storeWork, Artist: storeComposer, Name: "Shane Boose"}},
	}
}

func contractFactsTrackFetched(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeLinked, StoreRecordingA, StoreRecordingB)
	if err := f.SaveRecording(t.Context(), storeRecording(StoreRecordingA, 2025), storeNow); err != nil {
		t.Fatalf("SaveRecording: %v", err)
	}
	counts := []store.ListenCount{{MusicBrainz: StoreRecordingA, Listens: 120, Listeners: 30, Known: true}, {MusicBrainz: StoreRecordingB}}
	if err := f.SaveListens(t.Context(), counts, storeNow); err != nil {
		t.Fatalf("SaveListens: %v", err)
	}

	stored := mustStored(t, f, storeTrackKey)

	_, detailB := stored.Details[StoreRecordingB].At()
	if !fetchedNow(stored.Details[StoreRecordingA]) || detailB {
		t.Errorf("details = %+v, want recording A fetched now and B never", stored.Details)
	}
	if !fetchedNow(stored.Listens[StoreRecordingA]) || !fetchedNow(stored.Listens[StoreRecordingB]) {
		t.Errorf("listens = %+v, want both fetched now, B as known absent", stored.Listens)
	}
}

func storeGroup(release core.RecordType, year int) store.ReleaseGroup {
	return store.ReleaseGroup{MusicBrainz: StoreGroup, Title: "I Barely Know Her", Release: release, Year: year, Credits: []store.Credit{{Artist: storeComposer, Name: "sombr"}}}
}

func contractFactsAlbumFetched(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	steps := []error{
		f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeAlbum, 2025), storeNow),
		f.SaveReleases(t.Context(), StoreGroup, store.Releases{Label: "Warner", Barcode: storeBarcode}, storeNow),
		f.SaveCover(t.Context(), StoreGroup, store.Cover{URL: "https://coverartarchive.org/release-group/c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f/front-500", Found: true}, storeNow),
		f.SaveCopyright(t.Context(), storeBarcode, store.Copyright{Text: "2025 Warner Records", Found: true}, storeNow),
	}
	for i, err := range steps {
		if err != nil {
			t.Fatalf("save %d: %v", i, err)
		}
	}

	stored := mustStored(t, f, storeAlbumKey)

	if !fetchedNow(stored.Releases) || stored.Barcode != storeBarcode || !fetchedNow(stored.Cover) || !fetchedNow(stored.Copyright) {
		t.Errorf("stored = %+v, want its releases with the barcode, its cover and its copyright fetched now", stored)
	}
	if len(stored.Details) != 0 || stored.Missing {
		t.Errorf("stored = %+v, want no fetched detail for a group the mirror holds", stored)
	}
}

func contractFactsAlbumHeld(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	mustSaveAll(t, f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeAlbum, 2025), storeNow))

	if stored := mustStored(t, f, storeAlbumKey); !stored.HasLink || stored.Missing {
		t.Errorf("stored = %+v, want the link and its group held", stored)
	}
}

func contractFactsAlbumLeft(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	mustSaveAll(t, f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeAlbum, 2025), storeNow))
	mustSaveAll(t, f.DropReleaseGroup(StoreGroup))

	if stored := mustStored(t, f, storeAlbumKey); !stored.HasLink || !stored.Missing {
		t.Errorf("stored = %+v, want the link kept and its group missing, so it is linked again", stored)
	}
}

func contractFactsArtistHeld(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	mustSaveAll(t, f.SaveArtist(t.Context(), store.Artist{MusicBrainz: StoreArtist, Name: "sombr"}, storeNow))

	if stored := mustStored(t, f, storeArtistKey); !stored.HasLink || stored.Missing || len(stored.Details) != 0 {
		t.Errorf("stored = %+v, want the artist held and no fetched detail", stored)
	}
}

func contractFactsTrackNeverMissing(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeLinked, StoreRecordingA)

	if stored := mustStored(t, f, storeTrackKey); !stored.HasLink || stored.Missing {
		t.Errorf("stored = %+v, want a track's recording never missing: it is fetched, not mirrored", stored)
	}
}

func contractFactsReleasesFirst(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	mustSaveAll(t,
		f.SaveReleases(t.Context(), StoreGroup, store.Releases{Label: "Warner", Barcode: storeBarcode}, storeNow),
		f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeAlbum, 2025), storeNow),
	)

	if facts := mustAlbumFacts(t, f); facts.Label != "Warner" || facts.Year != 2025 {
		t.Errorf("facts = %+v, want the Warner label kept from before the group reached the mirror", facts)
	}
}

func contractFactsReleasesAgain(t *testing.T, f SeededStoreFacts) {
	const reissue store.Barcode = "093624868765"
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	mustSaveAll(t,
		f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeAlbum, 2025), storeNow),
		f.SaveReleases(t.Context(), StoreGroup, store.Releases{Label: "Warner", Barcode: storeBarcode}, storeNow),
		f.SaveReleases(t.Context(), StoreGroup, store.Releases{Label: "Reprise", Barcode: reissue}, storeNow),
	)

	if stored := mustStored(t, f, storeAlbumKey); stored.Barcode != reissue {
		t.Errorf("stored barcode = %q, want %q from the second save", stored.Barcode, reissue)
	}
	if facts := mustAlbumFacts(t, f); facts.Label != "Reprise" {
		t.Errorf("facts label = %q, want Reprise from the second save", facts.Label)
	}
}

func contractFactsCompilation(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	mustSaveAll(t, f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeCompilation, 2011), storeNow))

	member, ok := memberOf(mustRecall(t, f, storeAlbumKey)[storeAlbumKey], StoreGroup)

	if !ok || member.Release != core.RecordTypeCompilation || member.Live {
		t.Errorf("member = %+v, want a studio compilation", member)
	}
	if facts := mustAlbumFacts(t, f); facts.Release != core.RecordTypeCompilation {
		t.Errorf("facts = %+v, want a compilation", facts)
	}
}

func mustRecall(t *testing.T, f ports.StoreFacts, keys ...store.Key) map[store.Key]store.Recalled {
	t.Helper()
	recalled, err := f.Recall(t.Context(), keys)
	if err != nil {
		t.Fatalf("Recall: %v", err)
	}
	return recalled
}

func memberOf(recalled store.Recalled, id core.MusicBrainzID) (store.Member, bool) {
	for _, m := range recalled.Members {
		if m.MusicBrainz == id {
			return m, true
		}
	}
	return store.Member{}, false
}

func contractFactsRecallTrack(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeLinked, StoreRecordingA, StoreRecordingB)
	a := storeRecording(StoreRecordingA, 2023)
	a.ISRCs = []string{"USUG12500001", "USUG12500002"}
	for _, r := range []store.Recording{a, storeRecording(StoreRecordingB, 2025)} {
		if err := f.SaveRecording(t.Context(), r, storeNow); err != nil {
			t.Fatalf("SaveRecording: %v", err)
		}
	}

	recalled := mustRecall(t, f, storeTrackKey, storeAlbumKey)

	got, ok := recalled[storeTrackKey]
	if _, other := recalled[storeAlbumKey]; !ok || other || len(got.Members) != 2 || got.Link.Link.Outcome() != store.OutcomeLinked {
		t.Fatalf("Recall = %+v, want the track with two members and nothing for the unlinked album", recalled)
	}
	first, _ := memberOf(got, StoreRecordingA)
	second, _ := memberOf(got, StoreRecordingB)
	isrcs := slices.Sorted(slices.Values(first.ISRCs))
	if first.Year != 2023 || second.Year != 2025 || !slices.Equal(isrcs, []string{"USUG12500001", "USUG12500002"}) || !slices.Equal(first.Composers, []string{"Shane Boose"}) {
		t.Errorf("members = %+v and %+v, want 2023 with both ISRCs and Shane Boose, then 2025", first, second)
	}
}

func contractFactsRecallCredits(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeLinked, StoreRecordingA)
	recording := storeRecording(StoreRecordingA, 2023)
	recording.Credits = []store.Credit{{Artist: storeComposer, Name: "sombr"}, {Artist: storeGuest, Name: "Guest"}}
	if err := f.SaveRecording(t.Context(), recording, storeNow); err != nil {
		t.Fatalf("SaveRecording: %v", err)
	}

	member, ok := memberOf(mustRecall(t, f, storeTrackKey)[storeTrackKey], StoreRecordingA)

	if !ok || !slices.Equal(member.Credits, recording.Credits) {
		t.Errorf("member = %+v, %v; want the credits sombr then Guest", member, ok)
	}
}

func contractFactsRecallAlbum(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	cover := "https://coverartarchive.org/release-group/c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f/front-500"
	if err := f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeEP, 2024), storeNow); err != nil {
		t.Fatalf("SaveReleaseGroup: %v", err)
	}
	if err := f.SaveCover(t.Context(), StoreGroup, store.Cover{URL: cover, Found: true}, storeNow); err != nil {
		t.Fatalf("SaveCover: %v", err)
	}

	member, ok := memberOf(mustRecall(t, f, storeAlbumKey)[storeAlbumKey], StoreGroup)

	if !ok || member.Release != core.RecordTypeEP || member.Year != 2024 || member.Cover != cover {
		t.Errorf("member = %+v, want an ep of 2024 with its cover", member)
	}
}

func contractFactsRecallNone(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeNone)

	got, ok := mustRecall(t, f, storeTrackKey)[storeTrackKey]

	if !ok || got.Link.Link.Outcome() != store.OutcomeNone || len(got.Members) != 0 || !got.Link.At.Equal(storeNow) {
		t.Errorf("Recall = %+v, %v; want none at the save time with no member", got, ok)
	}
}

func contractFactsRecallNoCover(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	if err := f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeAlbum, 2025), storeNow); err != nil {
		t.Fatalf("SaveReleaseGroup: %v", err)
	}
	if err := f.SaveCover(t.Context(), StoreGroup, store.Cover{}, storeNow); err != nil {
		t.Fatalf("SaveCover: %v", err)
	}

	member, ok := memberOf(mustRecall(t, f, storeAlbumKey)[storeAlbumKey], StoreGroup)

	if !ok || member.Cover != "" || member.Year != 2025 {
		t.Errorf("member = %+v, want the 2025 group without a cover", member)
	}
}

func contractFactsRecallLive(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	group := storeGroup(core.RecordTypeAlbum, 2019)
	group.Live = true
	if err := f.SaveReleaseGroup(t.Context(), group, storeNow); err != nil {
		t.Fatalf("SaveReleaseGroup: %v", err)
	}

	member, ok := memberOf(mustRecall(t, f, storeAlbumKey)[storeAlbumKey], StoreGroup)

	if !ok || !member.Live || member.Release != core.RecordTypeAlbum {
		t.Errorf("member = %+v, want a live album", member)
	}
}

func contractFactsRecallNotLive(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	live := storeGroup(core.RecordTypeAlbum, 2019)
	live.Live = true
	for _, group := range []store.ReleaseGroup{live, storeGroup(core.RecordTypeAlbum, 2019)} {
		if err := f.SaveReleaseGroup(t.Context(), group, storeNow); err != nil {
			t.Fatalf("SaveReleaseGroup: %v", err)
		}
	}

	member, ok := memberOf(mustRecall(t, f, storeAlbumKey)[storeAlbumKey], StoreGroup)

	if !ok || member.Live {
		t.Errorf("member = %+v, want the group saved again as studio to read as not live", member)
	}
}

const (
	StoreArtist  core.MusicBrainzID      = "f1a2b3c4-d5e6-4f7a-8b9c-0d1e2f3a4b5c"
	storeChannel core.ProviderExternalID = "UCyI0V6RmULLsRxegMTCmkWQ"
)

var storeArtistKey = store.Key{Kind: find.KindArtist, YouTube: storeChannel}

func contractFactsArtistGenreLeft(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	artist := store.Artist{MusicBrainz: StoreArtist, Name: "sombr", Tags: []store.Tag{{Name: "indie rock", Votes: 5, Genre: true}, {Name: "alternative", Votes: 2, Genre: true}}}
	mustSaveAll(t, f.SaveArtist(t.Context(), artist, storeNow), f.DropGenre("indie rock"))

	if facts := mustArtistFacts(t, f, storeChannel); !slices.Equal(facts.Genres, []string{"alternative"}) {
		t.Errorf("genres = %v, want [alternative]: indie rock is no genre once a packet deletes it", facts.Genres)
	}
}

func contractFactsAlbumGenreLeft(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	group := storeGroup(core.RecordTypeAlbum, 2025)
	group.Tags = []store.Tag{{Name: "bedroom pop", Votes: 5, Genre: true}, {Name: "indie pop", Votes: 2, Genre: true}}
	mustSaveAll(t, f.SaveReleaseGroup(t.Context(), group, storeNow), f.DropGenre("bedroom pop"))

	if facts := mustAlbumFacts(t, f); !slices.Equal(facts.Genres, []string{"indie pop"}) {
		t.Errorf("genres = %v, want [indie pop]: bedroom pop is no genre once a packet deletes it", facts.Genres)
	}
}

func mustArtistFacts(t *testing.T, f ports.StoreFacts, channel core.ProviderExternalID) store.ArtistFacts {
	t.Helper()
	facts, err := f.ArtistFacts(t.Context(), channel)
	if err != nil {
		t.Fatalf("ArtistFacts: %v", err)
	}
	return facts
}

func contractFactsArtist(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	artist := store.Artist{
		MusicBrainz: StoreArtist, Name: "sombr", Area: "United States", Rating: store.Rating{Value: 4.5, Votes: 3, Known: true},
		Tags: []store.Tag{{Name: "bedroom pop", Votes: 2, Genre: true}, {Name: "sad", Votes: 9}, {Name: "indie rock", Votes: 5, Genre: true}, {Name: "alternative", Votes: 2, Genre: true}},
	}
	if err := f.SaveArtist(t.Context(), artist, storeNow); err != nil {
		t.Fatalf("SaveArtist: %v", err)
	}

	facts := mustArtistFacts(t, f, storeChannel)

	if !facts.Found || facts.MusicBrainz != StoreArtist || facts.Area != "United States" || facts.Rating != (store.Rating{Value: 4.5, Votes: 3, Known: true}) {
		t.Errorf("facts = %+v, want sombr of the United States rated 4.5 by 3", facts)
	}
	if want := []string{"indie rock", "alternative", "bedroom pop"}; !slices.Equal(facts.Genres, want) {
		t.Errorf("genres = %v, want %v: genres only, most votes first, then by name", facts.Genres, want)
	}
	if facts.Link.Link.Outcome() != store.OutcomeLinked || facts.Link.Version != store.RuleVersion || !facts.Link.At.Equal(storeNow) {
		t.Errorf("link = %+v, want linked at the rule version and the save time", facts.Link)
	}
}

func contractFactsArtistUnknown(t *testing.T, f SeededStoreFacts) {
	if facts := mustArtistFacts(t, f, storeChannel); facts.Found {
		t.Errorf("facts = %+v, want not found", facts)
	}
}

func contractFactsArtistNone(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeNone)

	facts := mustArtistFacts(t, f, storeChannel)

	if !facts.Found || facts.Link.Link.Outcome() != store.OutcomeNone || facts.MusicBrainz != "" || !facts.Link.At.Equal(storeNow) {
		t.Errorf("facts = %+v, want the none link and no artist", facts)
	}
}

func contractFactsArtistNotFetched(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)

	facts := mustArtistFacts(t, f, storeChannel)

	if !facts.Found || facts.MusicBrainz != StoreArtist || facts.Area != "" || len(facts.Genres) != 0 || facts.Rating.Known || facts.Detailed {
		t.Errorf("facts = %+v, want the artist's id and no details", facts)
	}
	if stored := mustStored(t, f, storeArtistKey); !stored.Missing {
		t.Errorf("stored = %+v, want an artist the mirror does not hold missing", stored)
	}
}

func contractFactsArtistCatalogLinks(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	artist := store.Artist{MusicBrainz: StoreArtist, Name: "sombr", Apple: storeAppleArtist, Genius: "Sombr", Wikidata: "Q118206591"}
	if err := f.SaveArtist(t.Context(), artist, storeNow); err != nil {
		t.Fatalf("SaveArtist: %v", err)
	}

	facts := mustArtistFacts(t, f, storeChannel)

	if !facts.Detailed || facts.Apple != storeAppleArtist || facts.Genius != "Sombr" || facts.Wikidata != "Q118206591" {
		t.Errorf("facts = %+v, want the detailed artist with its Apple id, Genius page and Wikidata item", facts)
	}
}

func contractFactsArtistWithoutCatalogLinks(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	if err := f.SaveArtist(t.Context(), store.Artist{MusicBrainz: StoreArtist, Name: "sombr"}, storeNow); err != nil {
		t.Fatalf("SaveArtist: %v", err)
	}

	facts := mustArtistFacts(t, f, storeChannel)

	if !facts.Detailed || facts.Apple != "" || facts.Genius != "" || facts.Wikidata != "" {
		t.Errorf("facts = %+v, want the detailed artist with no catalog links", facts)
	}
}

func contractFactsArtistCatalogLinksAgain(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeArtistKey, store.OutcomeLinked, StoreArtist)
	first := store.Artist{MusicBrainz: StoreArtist, Name: "sombr", Genius: "Sombr", Wikidata: "Q118206591"}
	if err := f.SaveArtist(t.Context(), first, storeNow); err != nil {
		t.Fatalf("SaveArtist: %v", err)
	}
	again := store.Artist{MusicBrainz: StoreArtist, Name: "sombr", Apple: storeAppleArtist, Genius: "Sombr-music", Wikidata: "Q118206592"}
	if err := f.SaveArtist(t.Context(), again, storeNow.Add(time.Hour)); err != nil {
		t.Fatalf("SaveArtist again: %v", err)
	}

	facts := mustArtistFacts(t, f, storeChannel)

	if facts.Apple != storeAppleArtist || facts.Genius != "Sombr-music" || facts.Wikidata != "Q118206592" {
		t.Errorf("facts = %+v, want the links of the second fetch", facts)
	}
}

func mustAlbumFacts(t *testing.T, f ports.StoreFacts) store.AlbumFacts {
	t.Helper()
	facts, err := f.AlbumFacts(t.Context(), storeAlbumKey.YouTube)
	if err != nil {
		t.Fatalf("AlbumFacts: %v", err)
	}
	return facts
}

func mustSaveAll(t *testing.T, steps ...error) {
	t.Helper()
	for i, err := range steps {
		if err != nil {
			t.Fatalf("save %d: %v", i, err)
		}
	}
}

func contractFactsAlbum(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	group := store.ReleaseGroup{
		MusicBrainz: StoreGroup, Title: "I Barely Know Her", Release: core.RecordTypeEP, Live: true, Year: 2024,
		Rating: store.Rating{Value: 3.5, Votes: 4, Known: true},
		Tags:   []store.Tag{{Name: "indie pop", Votes: 2, Genre: true}, {Name: "seen live", Votes: 9}, {Name: "bedroom pop", Votes: 5, Genre: true}, {Name: "alt-pop", Votes: 2, Genre: true}},
	}
	mustSaveAll(t,
		f.SaveReleaseGroup(t.Context(), group, storeNow),
		f.SaveReleases(t.Context(), StoreGroup, store.Releases{Label: "Warner", Barcode: storeBarcode}, storeNow),
		f.SaveCover(t.Context(), StoreGroup, store.Cover{URL: "https://coverartarchive.org/release-group/c1d2e3f4/front-500", Found: true}, storeNow),
		f.SaveCopyright(t.Context(), storeBarcode, store.Copyright{Text: "2024 Warner Records", Found: true}, storeNow),
	)

	facts := mustAlbumFacts(t, f)

	if !facts.Found || facts.MusicBrainz != StoreGroup || facts.Release != core.RecordTypeEP || !facts.Live || facts.Year != 2024 ||
		facts.Rating != (store.Rating{Value: 3.5, Votes: 4, Known: true}) || facts.Label != "Warner" {
		t.Errorf("facts = %+v, want a live EP of 2024 on Warner, rated 3.5 by 4", facts)
	}
	if want := []string{"bedroom pop", "alt-pop", "indie pop"}; !slices.Equal(facts.Genres, want) {
		t.Errorf("genres = %v, want %v: genres only, most votes first, then by name", facts.Genres, want)
	}
	if facts.Cover != "https://coverartarchive.org/release-group/c1d2e3f4/front-500" || facts.Copyright != "2024 Warner Records" {
		t.Errorf("facts = %+v, want the Cover Art Archive front and the copyright of the barcode", facts)
	}
	if facts.Link.Link.Outcome() != store.OutcomeLinked || facts.Link.Version != store.RuleVersion || !facts.Link.At.Equal(storeNow) {
		t.Errorf("link = %+v, want linked at the rule version and the save time", facts.Link)
	}
}

func contractFactsAlbumUnknown(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeTrackKey, store.OutcomeLinked, StoreRecordingA)

	if facts := mustAlbumFacts(t, f); facts.Found {
		t.Errorf("facts = %+v, want not found", facts)
	}
}

func contractFactsAlbumNone(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeNone)

	facts := mustAlbumFacts(t, f)

	if !facts.Found || facts.Link.Link.Outcome() != store.OutcomeNone || facts.MusicBrainz != "" || !facts.Link.At.Equal(storeNow) {
		t.Errorf("facts = %+v, want the none link and no release group", facts)
	}
}

func contractFactsAlbumNotFetched(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)

	facts := mustAlbumFacts(t, f)

	if !facts.Found || facts.MusicBrainz != StoreGroup || facts.Release != core.RecordTypeUnknown || facts.Year != 0 || facts.Label != "" ||
		len(facts.Genres) != 0 || facts.Rating.Known || facts.Cover != "" || facts.Copyright != "" {
		t.Errorf("facts = %+v, want the release group's id and no details", facts)
	}
	if stored := mustStored(t, f, storeAlbumKey); !stored.Missing {
		t.Errorf("stored = %+v, want a group the mirror does not hold missing", stored)
	}
}

func contractFactsAlbumAbsent(t *testing.T, f SeededStoreFacts) {
	mustSaveLink(t, f, storeAlbumKey, store.OutcomeLinked, StoreGroup)
	mustSaveAll(t,
		f.SaveReleaseGroup(t.Context(), storeGroup(core.RecordTypeAlbum, 2025), storeNow),
		f.SaveReleases(t.Context(), StoreGroup, store.Releases{Label: "Warner", Barcode: storeBarcode}, storeNow),
		f.SaveCover(t.Context(), StoreGroup, store.Cover{}, storeNow),
		f.SaveCopyright(t.Context(), storeBarcode, store.Copyright{}, storeNow),
	)

	facts := mustAlbumFacts(t, f)

	if facts.Release != core.RecordTypeAlbum || facts.Year != 2025 || facts.Label != "Warner" || facts.Cover != "" || facts.Copyright != "" {
		t.Errorf("facts = %+v, want an album of 2025 on Warner with no cover and no copyright", facts)
	}
}
