package domain_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"testing"
)

func idGroup(rs ...domain.SearchResult) domain.ReleaseGroup {
	return domain.ReleaseGroup{Releases: rs, IDVerified: true}
}

func findRelease(t *testing.T, releases []domain.MergedRelease, title string) domain.MergedRelease {
	t.Helper()
	for _, m := range releases {
		if m.Result.Title == title {
			return m
		}
	}
	t.Fatalf("release %q not in merged output %+v", title, releases)
	return domain.MergedRelease{}
}

func TestMergeReleases_bestOfAcrossProviders(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d1", "Fully Loaded", memory.WithReleaseDate("2026-04-01"), memory.WithImageURL("cover-dz"), memory.WithRecordType("ep"))),
		idGroup(memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "Fully Loaded", memory.WithTrackCount(5), memory.WithRecordType("album"))),
		idGroup(memory.AlbumFrom(domain.ProviderSoundCloud, "s1", "Fully Loaded", memory.WithTrackCount(5), memory.WithReleaseDate("2026-04-01T00:00:00Z"))),
	}

	got := findRelease(t, domain.MergeReleases(groups), "Fully Loaded")

	if got.Result.ReleaseDate == "" {
		t.Error("ReleaseDate dropped — the F2 bug (a dateless variant masked the date)")
	}
	if got.Result.TrackCount != 5 {
		t.Errorf("TrackCount = %d, want 5 (best-of from Apple/SoundCloud)", got.Result.TrackCount)
	}
	if got.Result.ImageURL != "cover-dz" {
		t.Errorf("ImageURL = %q, want cover-dz (best-of from Deezer)", got.Result.ImageURL)
	}
	if rt := got.Result.RecordType; rt != "ep" {
		t.Errorf("record_type = %q, want ep (specific beats generic album)", rt)
	}
	if len(got.Result.Sources) != 3 {
		t.Errorf("sources = %d, want 3 unioned", len(got.Result.Sources))
	}
	if len(got.Providers) != 3 {
		t.Errorf("providers = %d, want 3 for corroboration", len(got.Providers))
	}
}

func TestMergeReleases_editionStaysItsOwnRelease(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(
			memory.AlbumFrom(domain.ProviderDeezer, "d-base", "2 Alivë"),
			memory.AlbumFrom(domain.ProviderDeezer, "d-pack", "2 Alivë (Geëk Pack)"),
		),
		idGroup(
			memory.AlbumFrom(domain.ProviderITunes, "i-base", "2 Alivë", memory.WithTrackCount(20)),
			memory.AlbumFrom(domain.ProviderITunes, "i-pack", "2 Alivë (Geëk Pack)", memory.WithTrackCount(29)),
		),
	}

	merged := domain.MergeReleases(groups)

	if len(merged) != 2 {
		t.Fatalf("merged %d releases, want 2 (base and edition apart)", len(merged))
	}
	if got := findRelease(t, merged, "2 Alivë").Result.TrackCount; got != 20 {
		t.Errorf("base TrackCount = %d, want 20 (the edition's 29 leaked in)", got)
	}
	if got := findRelease(t, merged, "2 Alivë (Geëk Pack)").Result.TrackCount; got != 29 {
		t.Errorf("edition TrackCount = %d, want 29", got)
	}
}

func TestMergeReleases_versionQualifierSplitsButCreditDoesNot(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(
			memory.AlbumFrom(domain.ProviderDeezer, "d1", "MELTDOWN (feat. Drake)"),
			memory.AlbumFrom(domain.ProviderDeezer, "d2", "MELTDOWN (feat. Drake) (Instrumental)"),
			memory.AlbumFrom(domain.ProviderDeezer, "d3", "Iris Green (feat. Future)"),
		),
		idGroup(
			memory.AlbumFrom(domain.ProviderITunes, "i1", "MELTDOWN (feat. Drake)"),
			memory.AlbumFrom(domain.ProviderITunes, "i2", "MELTDOWN [Instrumental] (feat. Drake)"),
			memory.AlbumFrom(domain.ProviderITunes, "i3", "Iris Green (with Future)"),
		),
	}

	merged := domain.MergeReleases(groups)

	if len(merged) != 3 {
		t.Fatalf("merged %d releases, want 3 (song, its instrumental, Iris Green)", len(merged))
	}
	for _, title := range []string{"MELTDOWN (feat. Drake)", "MELTDOWN (feat. Drake) (Instrumental)", "Iris Green (feat. Future)"} {
		if got := len(findRelease(t, merged, title).Providers); got != 2 {
			t.Errorf("%q providers = %d, want 2 (same release on both)", title, got)
		}
	}
}

func TestMergeReleases_singleProviderReleaseSurvivesIntact(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "enc", "REST IN BASS: ENCORE", memory.WithReleaseDate("2025-12-25"), memory.WithImageURL("c"), memory.WithRecordType("album"))),
	}

	got := findRelease(t, domain.MergeReleases(groups), "REST IN BASS: ENCORE")

	if got.Result.ReleaseDate != "2025-12-25" {
		t.Errorf("ReleaseDate = %q, want 2025-12-25 (single-source release kept intact)", got.Result.ReleaseDate)
	}
	if len(got.Providers) != 1 {
		t.Errorf("providers = %d, want 1 (single-source, for the keep step to weigh)", len(got.Providers))
	}
	if got.HasStrongID {
		t.Error("HasStrongID = true, want false (no UPC/MBID/ISRC on this variant)")
	}
}

func TestMergeReleases_coverAndYearCombine(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderTheAudioDB, "l1", "Closed Captions", memory.WithImageURL("cover-other"))),
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d9", "closed captions", memory.WithReleaseDate("2023-07-21"))),
	}

	merged := domain.MergeReleases(groups)
	if len(merged) != 1 {
		t.Fatalf("clusters = %d, want 1 (case-insensitive title match)", len(merged))
	}
	got := merged[0]
	if got.Result.ImageURL != "cover-other" {
		t.Errorf("ImageURL = %q, want cover-other", got.Result.ImageURL)
	}
	if got.Result.ReleaseDate != "2023-07-21" {
		t.Errorf("ReleaseDate = %q, want 2023-07-21", got.Result.ReleaseDate)
	}
}

func TestMergeReleases_adoptedArtworkKeepsItsSourceTag(t *testing.T) {
	withArtworkSource := func(s domain.ProviderKey) func(*domain.SearchResult) {
		return func(r *domain.SearchResult) { r.ArtworkSource = s }
	}
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d1", "Nafi", withArtworkSource("deezer-stale"))),
		idGroup(memory.AlbumFrom(domain.ProviderITunes, "i1", "Nafi", memory.WithImageURL("cover-it"), withArtworkSource("itunes"))),
	}

	got := findRelease(t, domain.MergeReleases(groups), "Nafi")

	if got.Result.ImageURL != "cover-it" {
		t.Errorf("ImageURL = %q, want cover-it (adopted from iTunes)", got.Result.ImageURL)
	}
	if got.Result.ArtworkSource != "itunes" {
		t.Errorf("ArtworkSource = %q, want itunes (must travel with the adopted URL)", got.Result.ArtworkSource)
	}
}

func TestMergeReleases_strongIDDetected(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "Sayso Says", memory.WithUPC("00888880000"))),
	}
	if !findRelease(t, domain.MergeReleases(groups), "Sayso Says").HasStrongID {
		t.Error("HasStrongID = false, want true (UPC present)")
	}
}

func TestMergeReleases_strongIDDetectedFromTypedUPC(t *testing.T) {
	withTypedUPC := func(u string) func(*domain.SearchResult) {
		return func(r *domain.SearchResult) { r.UPC = u }
	}
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "Sayso Says", withTypedUPC("00888880000"))),
	}
	got := findRelease(t, domain.MergeReleases(groups), "Sayso Says")
	if !got.HasStrongID {
		t.Error("HasStrongID = false, want true (typed UPC present)")
	}
}

func TestMergeReleases_typedUPCFolds(t *testing.T) {
	withTypedUPC := func(u string) func(*domain.SearchResult) {
		return func(r *domain.SearchResult) { r.UPC = u }
	}
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d1", "Nafi")),
		idGroup(memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "Nafi", withTypedUPC("00888880000"))),
	}
	if got := findRelease(t, domain.MergeReleases(groups), "Nafi"); got.Result.UPC != "00888880000" {
		t.Errorf("merged UPC = %q, want the Apple variant's typed UPC", got.Result.UPC)
	}
}

func withMBID(id string) func(*domain.SearchResult) {
	return func(r *domain.SearchResult) { r.ReleaseGroupMBID = domain.MusicBrainzID(id) }
}

func withYear(y int) func(*domain.SearchResult) {
	return func(r *domain.SearchResult) { r.Year = y }
}

func TestMergeReleases_differentMBIDsStayApart(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(
			memory.AlbumFrom(domain.ProviderMusicBrainz, "mb-blue", "Weezer", withMBID("blue"), memory.WithReleaseDate("1994-05-10"), memory.WithImageURL("blue.jpg")),
			memory.AlbumFrom(domain.ProviderMusicBrainz, "mb-green", "Weezer", withMBID("green"), memory.WithReleaseDate("2001-05-15"), memory.WithImageURL("green.jpg")),
		),
		idGroup(memory.AlbumFrom(domain.ProviderSpotify, "sp-blue", "Weezer", memory.WithReleaseDate("1994"))),
	}

	merged := domain.MergeReleases(groups)

	if len(merged) != 2 {
		t.Fatalf("merged %d releases, want 2 (Blue and Green apart)", len(merged))
	}
	wantCover := map[string]string{"blue": "blue.jpg", "green": "green.jpg"}
	for _, m := range merged {
		if m.Result.ImageURL != wantCover[string(m.Result.ReleaseGroupMBID)] {
			t.Errorf("MBID %q cover = %q, want %q (artwork leaked across albums)", m.Result.ReleaseGroupMBID, m.Result.ImageURL, wantCover[string(m.Result.ReleaseGroupMBID)])
		}
	}
}

func TestMergeReleases_differentUPCsStayApart(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderITunes, "i1", "Weezer", memory.WithUPC("111"))),
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d1", "Weezer", memory.WithUPC("222"))),
	}

	if n := len(domain.MergeReleases(groups)); n != 2 {
		t.Errorf("merged %d releases, want 2 (different UPCs)", n)
	}
}

func TestMergeReleases_sameTitleWithDifferentIDsFromOneProviderStaysApart(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(
			memory.AlbumFrom(domain.ProviderDeezer, "d1", "Weezer"),
			memory.AlbumFrom(domain.ProviderDeezer, "d2", "Weezer"),
		),
	}

	if n := len(domain.MergeReleases(groups)); n != 2 {
		t.Errorf("merged %d releases, want 2 (one provider, two ids)", n)
	}
}

func TestMergeReleases_yearFollowsTheMergedDate(t *testing.T) {
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderSpotify, "sp", "Pinkerton", withYear(2011))),
		idGroup(memory.AlbumFrom(domain.ProviderMusicBrainz, "mb", "Pinkerton", memory.WithReleaseDate("1996-09-24"))),
	}

	got := findRelease(t, domain.MergeReleases(groups), "Pinkerton")

	if got.Result.ReleaseDate != "1996-09-24" || got.Result.Year != 1996 {
		t.Errorf("date %q year %d, want 1996-09-24 and 1996", got.Result.ReleaseDate, got.Result.Year)
	}
}

func mergePair(t *testing.T, first, second domain.SearchResult) domain.SearchResult {
	t.Helper()
	merged := domain.MergeReleases([]domain.ReleaseGroup{idGroup(first), idGroup(second)})
	if len(merged) != 1 {
		t.Fatalf("MergeReleases kept %d releases, want the two variants merged into 1: %+v", len(merged), merged)
	}
	return merged[0].Result
}

func TestMergeReleases_prefersIdentityCoverOverPlainProviderCover(t *testing.T) {
	plain := memory.AlbumFrom(domain.ProviderDeezer, "d1", "No Idea", memory.WithImageURL("https://deezer/plain.jpg"))
	plain.ArtworkSource = "deezer"
	identity := memory.AlbumFrom(domain.ProviderMusicBrainz, "m1", "No Idea", memory.WithImageURL("https://caa/identity.jpg"))
	identity.ReleaseGroupMBID = "mbid-noidea"
	identity.ArtworkSource = "coverartarchive"

	if got := mergePair(t, plain, identity); got.ImageURL != "https://caa/identity.jpg" || got.ArtworkSource != "coverartarchive" {
		t.Errorf("cover = (%q, %q), want the identity-pinned cover to win", got.ImageURL, got.ArtworkSource)
	}
	if got := mergePair(t, identity, plain); got.ImageURL != "https://caa/identity.jpg" || got.ArtworkSource != "coverartarchive" {
		t.Errorf("cover with the identity variant first = (%q, %q), want the identity-pinned cover to win", got.ImageURL, got.ArtworkSource)
	}
}

func TestMergeReleases_identityGainedFromALaterVariantDoesNotPromoteAnEarlierPlainCover(t *testing.T) {
	plain := memory.AlbumFrom(domain.ProviderDeezer, "d1", "No Idea", memory.WithImageURL("https://deezer/plain.jpg"))
	plain.ArtworkSource = "deezer"
	coverless := memory.AlbumFrom(domain.ProviderMusicBrainz, "m1", "No Idea")
	coverless.ReleaseGroupMBID = "mbid-noidea"
	identity := memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "No Idea", memory.WithImageURL("https://caa/identity.jpg"))
	identity.ReleaseGroupMBID = "mbid-noidea"
	identity.ArtworkSource = "coverartarchive"

	merged := domain.MergeReleases([]domain.ReleaseGroup{idGroup(plain), idGroup(coverless), idGroup(identity)})

	if len(merged) != 1 {
		t.Fatalf("MergeReleases kept %d releases, want the three variants merged into 1: %+v", len(merged), merged)
	}
	if got := merged[0].Result; got.ImageURL != "https://caa/identity.jpg" || got.ArtworkSource != "coverartarchive" {
		t.Errorf("cover = (%q, %q), want the identity-pinned cover, not the plain cover that only borrowed an MBID", got.ImageURL, got.ArtworkSource)
	}
}

func TestMergeReleases_equallyRankedCoversKeepTheFirst(t *testing.T) {
	first := memory.AlbumFrom(domain.ProviderDeezer, "d1", "Blue", memory.WithImageURL("https://deezer/first.jpg"))
	first.ArtworkSource = "deezer"
	second := memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "Blue", memory.WithImageURL("https://apple/second.jpg"))
	second.ArtworkSource = "applemusic"

	if got := mergePair(t, first, second); got.ImageURL != "https://deezer/first.jpg" || got.ArtworkSource != "deezer" {
		t.Errorf("cover = (%q, %q), want the first variant's equally ranked cover", got.ImageURL, got.ArtworkSource)
	}
}

func TestMergeReleases_fallsBackToTheOnlyCoverForCoverage(t *testing.T) {
	coverless := memory.AlbumFrom(domain.ProviderMusicBrainz, "m1", "No Idea")
	coverless.ReleaseGroupMBID = "mbid-noidea"
	covered := memory.AlbumFrom(domain.ProviderDeezer, "d1", "No Idea", memory.WithImageURL("https://deezer/cover.jpg"))
	covered.ArtworkSource = "deezer"

	if got := mergePair(t, coverless, covered); got.ImageURL != "https://deezer/cover.jpg" || got.ArtworkSource != "deezer" {
		t.Errorf("cover = (%q, %q), want the only available cover for coverage", got.ImageURL, got.ArtworkSource)
	}
}

func TestMergeReleases_coverlessVariantsCarryTheLaterSourceTag(t *testing.T) {
	first := memory.AlbumFrom(domain.ProviderMusicBrainz, "m1", "No Idea")
	first.ReleaseGroupMBID = "mbid-noidea"
	first.ArtworkSource = "coverartarchive"
	second := memory.AlbumFrom(domain.ProviderDeezer, "d1", "No Idea")
	second.ArtworkSource = "deezer"

	if got := mergePair(t, first, second); got.ImageURL != "" || got.ArtworkSource != "deezer" {
		t.Errorf("cover = (%q, %q), want no cover tagged with the later variant's source", got.ImageURL, got.ArtworkSource)
	}
}

func TestMergeReleases_releaseDatePrefersPrecision(t *testing.T) {
	yearOnly := memory.AlbumFrom(domain.ProviderDeezer, "d1", "Blue", memory.WithReleaseDate("2020"))
	fullDate := memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "Blue", memory.WithReleaseDate("2020-05-01"))

	if got := mergePair(t, yearOnly, fullDate).ReleaseDate; got != "2020-05-01" {
		t.Errorf("ReleaseDate(year, full) = %q, want the full date", got)
	}
	if got := mergePair(t, fullDate, yearOnly).ReleaseDate; got != "2020-05-01" {
		t.Errorf("ReleaseDate(full, year) = %q, want the full date", got)
	}
}

func TestMergeReleases_typedRecordTypeAndTierFallBack(t *testing.T) {
	untyped := memory.AlbumFrom(domain.ProviderDeezer, "1", "Blue")
	typed := memory.AlbumFrom(domain.ProviderYouTube, "2", "Blue", memory.WithRecordType("Album"))
	typed.ResolutionTier = domain.StampResolutionTier(domain.EntityResolutionNone)

	got := mergePair(t, untyped, typed)
	if got.RecordType != "Album" {
		t.Errorf("RecordType = %q, want the only present (unrecognised) type Album", got.RecordType)
	}
	if got.ResolutionTier != typed.ResolutionTier {
		t.Errorf("ResolutionTier = %+v, want the second variant's stamp when the first has none", got.ResolutionTier)
	}

	untyped.ResolutionTier = domain.StampResolutionTier(domain.EntityResolutionISRC)
	if got := mergePair(t, untyped, typed); got.ResolutionTier != untyped.ResolutionTier {
		t.Errorf("ResolutionTier = %+v, want the first variant's stamp to win", got.ResolutionTier)
	}
}

func TestSourceKey_distinguishesIDPrefixes(t *testing.T) {
	if domain.SourceKey(domain.ProviderDeezer, "1") == domain.SourceKey(domain.ProviderDeezer, "11") {
		t.Error(`SourceKey("deezer","1") collides with SourceKey("deezer","11")`)
	}
}

func mergedRelease(title string, recordType domain.RecordType, trackCount int) domain.MergedRelease {
	return domain.MergedRelease{Result: memory.NewResult(
		0,
		title,
		memory.WithTrackCount(trackCount),
		memory.WithRecordType(recordType),
	)}
}

func TestNormalizeRecordType(t *testing.T) {
	tests := []struct {
		name       string
		recordType domain.RecordType
		trackCount int
		want       domain.RecordType
	}{
		{"explicit single", "single", 0, "single"},
		{"explicit ep", "ep", 5, "ep"},
		{"explicit album", "album", 12, "album"},
		{"compilation folds into album", "compilation", 20, "album"},
		{"unknown defaults to album", "", 0, "album"},
		{"one-track album is a single", "album", 1, "single"},
		{"one-track unknown is a single", "", 1, "single"},
	}
	for _, tt := range tests {
		got := domain.NormalizeRecordType(mergedRelease(tt.name, tt.recordType, tt.trackCount))
		if got != tt.want {
			t.Errorf("%s: NormalizeRecordType = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func keepCase(providers int, idVerified, strongID bool) domain.MergedRelease {
	ps := map[domain.ProviderName]bool{}
	names := []domain.ProviderName{domain.ProviderDeezer, domain.ProviderTheAudioDB, domain.ProviderITunes}
	for i := 0; i < providers && i < len(names); i++ {
		ps[names[i]] = true
	}
	return domain.MergedRelease{Providers: ps, IDVerified: idVerified, HasStrongID: strongID}
}

func TestKeepRelease(t *testing.T) {
	tests := []struct {
		name string
		m    domain.MergedRelease
		want bool
	}{
		{"id-verified (ENCORE)", keepCase(1, true, false), true},
		{"name-fetched single source, no id (namesake)", keepCase(1, false, false), false},
		{"two by-name providers, no id-verified (still a namesake)", keepCase(2, false, false), false},
		{"strong id but not id-verified (namesake with own MBID)", keepCase(1, false, true), false},
		{"id-verified + by-name enrichment", keepCase(2, true, true), true},
	}
	for _, tt := range tests {
		if got := domain.KeepRelease(tt.m); got != tt.want {
			t.Errorf("%s: KeepRelease = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestFilterKept_dropsOnlyTheNamesake(t *testing.T) {
	releases := []domain.MergedRelease{
		{Result: memory.NewResult(0, "Empty Clip"), IDVerified: true, Providers: map[domain.ProviderName]bool{domain.ProviderDeezer: true}},
		{Result: memory.NewResult(0, "Wrong Che Single"), Providers: map[domain.ProviderName]bool{domain.ProviderTheAudioDB: true}},
		{Result: memory.NewResult(0, "REST IN BASS: ENCORE"), IDVerified: true, Providers: map[domain.ProviderName]bool{domain.ProviderDeezer: true}},
	}
	kept := domain.FilterKept(releases)
	if len(kept) != 2 {
		t.Fatalf("kept %d, want 2 (namesake dropped, both real releases kept)", len(kept))
	}
	for _, m := range kept {
		if m.Result.Title == "Wrong Che Single" {
			t.Error("namesake survived the filter")
		}
	}
}

func TestMergeReleases_albumAndSameTitledSingleStayApart(t *testing.T) {
	got := domain.MergeReleases([]domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d-album", "Lover", memory.WithRecordType("album"), memory.WithTrackCount(18))),
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d-single", "Lover", memory.WithRecordType("single"), memory.WithTrackCount(1))),
	})
	if len(got) != 2 {
		t.Fatalf("want album and single as two cards, got %d: %+v", len(got), got)
	}
}

func TestMergeReleases_sameAlbumAcrossProvidersStillMerges(t *testing.T) {
	got := domain.MergeReleases([]domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderDeezer, "d1", "Lover", memory.WithRecordType("album"))),
		idGroup(memory.AlbumFrom(domain.ProviderAppleMusic, "a1", "Lover", memory.WithRecordType("album"))),
	})
	if len(got) != 1 {
		t.Fatalf("want one merged card, got %d", len(got))
	}
}

func TestMergeReleases_releaseAndReleaseGroupMBIDsAreNotCompared(t *testing.T) {
	withReleaseGroup := func(id string) func(*domain.SearchResult) {
		return func(r *domain.SearchResult) { r.ReleaseGroupMBID = domain.MusicBrainzID(id) }
	}
	withRelease := func(id string) func(*domain.SearchResult) {
		return func(r *domain.SearchResult) { r.ReleaseMBID = domain.MusicBrainzID(id) }
	}
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderMusicBrainz, "mb", "Pinkerton", withReleaseGroup("rg-uuid"))),
		idGroup(memory.AlbumFrom(domain.ProviderTheAudioDB, "lf", "Pinkerton", withRelease("release-uuid"))),
	}

	merged := domain.MergeReleases(groups)

	if len(merged) != 1 {
		t.Fatalf("merged %d releases, want 1 (a release MBID must not be compared with a release-group MBID)", len(merged))
	}
	if got := merged[0].Result; got.ReleaseGroupMBID != "rg-uuid" || got.ReleaseMBID != "release-uuid" {
		t.Errorf("merged MBIDs = rg %q release %q, want both carried", got.ReleaseGroupMBID, got.ReleaseMBID)
	}
}

func TestMergeReleases_differentReleaseGroupMBIDsStillStayApart(t *testing.T) {
	withReleaseGroup := func(id string) func(*domain.SearchResult) {
		return func(r *domain.SearchResult) { r.ReleaseGroupMBID = domain.MusicBrainzID(id) }
	}
	groups := []domain.ReleaseGroup{
		idGroup(memory.AlbumFrom(domain.ProviderMusicBrainz, "mb-blue", "Weezer", withReleaseGroup("blue"))),
		idGroup(memory.AlbumFrom(domain.ProviderMusicBrainz, "mb-green", "Weezer", withReleaseGroup("green"))),
	}

	if n := len(domain.MergeReleases(groups)); n != 2 {
		t.Errorf("merged %d releases, want 2 (different release groups)", n)
	}
}
