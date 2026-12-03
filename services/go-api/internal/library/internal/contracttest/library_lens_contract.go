package contracttest

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/ports"
	sharedids "altune/go-api/internal/shared/ids"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type LibraryLensUnderTest interface {
	ports.TrackAdder
	ports.LibraryViewRepository
}

type lensTrack struct {
	title       string
	artist      string
	album       string
	year        *int
	albumArtist *string
	artwork     *string
	addedAt     time.Time
}

type libraryLensSuite struct {
	newRepo func(t *testing.T) LibraryLensUnderTest
	base    time.Time
}

func LibraryLensContract(t *testing.T, newRepo func(t *testing.T) LibraryLensUnderTest) {
	suite := &libraryLensSuite{newRepo: newRepo, base: time.Now().UTC().Truncate(time.Second)}

	t.Run("tracks sort by recency, case-insensitive title and year with unknown years last", suite.tracksSortByEachOrder)
	t.Run("tracks that tie on the sort key are ordered by id descending", suite.tracksTiedOnSortKeyOrderByIdDescending)
	t.Run("tracks page by limit and offset with an exact total on every page", suite.tracksPageWithExactTotal)
	t.Run("tracks pages walk the library once in order", suite.trackPagesWalkTheLibraryOnce)
	t.Run("tracks search title, artist and album case-insensitively and literally", suite.tracksSearchIsCaseInsensitiveAndLiteral)
	t.Run("tracks of an empty library are an empty page with total 0", suite.tracksOfEmptyLibraryAreEmpty)
	t.Run("tracks never include another user's", suite.tracksAreIsolatedPerUser)

	t.Run("albums sort alphabetically, by year with unknown years last, and by recency", suite.albumsSortByEachOrder)
	t.Run("albums that tie on the sort key are ordered by group key", suite.albumsTiedOnSortKeyOrderByKey)
	t.Run("albums page by limit and offset and the last page is short", suite.albumsPageByLimitAndOffset)
	t.Run("albums with no limit return every group", suite.albumsWithoutLimitReturnEveryGroup)
	t.Run("albums coalesce case variants and take the latest known artwork and year", suite.albumsCoalesceVariants)
	t.Run("albums group a compilation by its album artist and keep same-named albums by others apart", suite.albumsGroupByAlbumArtist)
	t.Run("albums search album, artist and album artist but not title, and count only matching tracks", suite.albumsSearch)
	t.Run("albums of an empty library are empty", suite.albumsOfEmptyLibraryAreEmpty)
	t.Run("albums never include another user's", suite.albumsAreIsolatedPerUser)

	t.Run("artists sort alphabetically and by recency, and year sort is recency", suite.artistsSortByEachOrder)
	t.Run("artists that tie on the sort key are ordered by group key", suite.artistsTiedOnSortKeyOrderByKey)
	t.Run("artists page by limit and offset and the last page is short", suite.artistsPageByLimitAndOffset)
	t.Run("artists with no limit return every group", suite.artistsWithoutLimitReturnEveryGroup)
	t.Run("artists coalesce case variants and take the latest known artwork", suite.artistsCoalesceVariants)
	t.Run("artists search the artist only, literally, and count only matching tracks", suite.artistsSearch)
	t.Run("artists of an empty library are empty", suite.artistsOfEmptyLibraryAreEmpty)
	t.Run("artists never include another user's", suite.artistsAreIsolatedPerUser)
}

func (s *libraryLensSuite) at(offset time.Duration) time.Time {
	return s.base.Add(offset)
}

func lensAdd(t *testing.T, repo LibraryLensUnderTest, userId sharedids.UserId, spec lensTrack) *domain.Track {
	t.Helper()
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: spec.title, Artist: spec.artist, Album: spec.album}, time.Now, randomIDs)
	if err != nil {
		t.Fatalf("NewTrack(%q): %v", spec.title, err)
	}
	amendTrack(track, func(s *domain.TrackSnapshot) {
		s.Year = spec.year
		s.ArtworkURL = spec.artwork
		if spec.albumArtist != nil {
			s.AlbumArtist = spec.albumArtist
		}
		s.AddedAt = spec.addedAt
	})
	if _, created, err := repo.Add(t.Context(), track); err != nil || !created {
		t.Fatalf("Add(%q) created=%v: %v", spec.title, created, err)
	}
	return track
}

func lensAddAll(t *testing.T, repo LibraryLensUnderTest, userId sharedids.UserId, specs []lensTrack) []*domain.Track {
	t.Helper()
	tracks := make([]*domain.Track, len(specs))
	for i, spec := range specs {
		tracks[i] = lensAdd(t, repo, userId, spec)
	}
	return tracks
}

func trackTitles(tracks []*domain.Track) []string {
	out := make([]string, len(tracks))
	for i, track := range tracks {
		out[i] = track.Title()
	}
	return out
}

func trackIDStrings(tracks []*domain.Track) []string {
	out := make([]string, len(tracks))
	for i, track := range tracks {
		out[i] = track.ID().String()
	}
	return out
}

func idsDescending(tracks []*domain.Track) []string {
	out := trackIDStrings(tracks)
	slices.Sort(out)
	slices.Reverse(out)
	return out
}

func albumKeys(groups []domain.AlbumGroup) []string {
	out := make([]string, len(groups))
	for i, g := range groups {
		out[i] = g.Key
	}
	return out
}

func albumNames(groups []domain.AlbumGroup) []string {
	out := make([]string, len(groups))
	for i, g := range groups {
		out[i] = g.Album
	}
	return out
}

func artistKeys(groups []domain.ArtistGroup) []string {
	out := make([]string, len(groups))
	for i, g := range groups {
		out[i] = g.Key
	}
	return out
}

func artistNames(groups []domain.ArtistGroup) []string {
	out := make([]string, len(groups))
	for i, g := range groups {
		out[i] = g.Artist
	}
	return out
}

func expectStrings(t *testing.T, label string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %q, want %q", label, got, want)
	}
}

func expectPages(t *testing.T, label string, want []string, limit int, fetch func(offset int) []string) {
	t.Helper()
	for offset := 0; offset < len(want); offset += limit {
		end := min(offset+limit, len(want))
		expectStrings(t, label+" page at offset "+strconv.Itoa(offset), fetch(offset), want[offset:end])
	}
	expectStrings(t, label+" page past the end", fetch(len(want)+limit), []string{})
}

func expectThreeGroupPages(t *testing.T, want []string, fetch func(limit, offset int) []string) {
	t.Helper()
	cases := []struct {
		name          string
		limit, offset int
		want          []string
	}{
		{"first page", 1, 0, want[0:1]},
		{"middle page", 1, 1, want[1:2]},
		{"last page", 1, 2, want[2:3]},
		{"short last page", 2, 2, want[2:3]},
		{"exact boundary", 3, 0, want},
		{"limit above the count", 50, 0, want},
		{"offset at the count", 2, 3, []string{}},
		{"past the end", 2, 10, []string{}},
	}
	for _, c := range cases {
		expectStrings(t, c.name, fetch(c.limit, c.offset), c.want)
	}
}

func (s *libraryLensSuite) listTracks(t *testing.T, repo LibraryLensUnderTest, userId sharedids.UserId, query domain.LibraryQuery) ([]*domain.Track, int) {
	t.Helper()
	tracks, total, err := repo.ListFilteredForUser(t.Context(), userId, query)
	if err != nil {
		t.Fatalf("ListFilteredForUser(%+v): %v", query, err)
	}
	return tracks, total
}

func (s *libraryLensSuite) listAlbums(t *testing.T, repo LibraryLensUnderTest, userId sharedids.UserId, query domain.LibraryQuery) []domain.AlbumGroup {
	t.Helper()
	groups, err := repo.ListAlbumsForUser(t.Context(), userId, query)
	if err != nil {
		t.Fatalf("ListAlbumsForUser(%+v): %v", query, err)
	}
	return groups
}

func (s *libraryLensSuite) listArtists(t *testing.T, repo LibraryLensUnderTest, userId sharedids.UserId, query domain.LibraryQuery) []domain.ArtistGroup {
	t.Helper()
	groups, err := repo.ListArtistsForUser(t.Context(), userId, query)
	if err != nil {
		t.Fatalf("ListArtistsForUser(%+v): %v", query, err)
	}
	return groups
}

var allSorts = []domain.LibrarySort{domain.SortRecent, domain.SortAlphabetical, domain.SortYear}

func (s *libraryLensSuite) tracksSortByEachOrder(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "Alpha", artist: "Artist A", album: "Alpha Album", year: new(2000), addedAt: s.at(-3 * time.Hour)},
		{title: "bravo", artist: "Artist B", album: "Bravo Album", year: new(2020), addedAt: s.at(-2 * time.Hour)},
		{title: "Charlie", artist: "Artist C", album: "Charlie Album", addedAt: s.at(-time.Hour)},
	})

	cases := []struct {
		sort domain.LibrarySort
		want []string
	}{
		{domain.SortRecent, []string{"Charlie", "bravo", "Alpha"}},
		{domain.SortAlphabetical, []string{"Alpha", "bravo", "Charlie"}},
		{domain.SortYear, []string{"bravo", "Alpha", "Charlie"}},
	}
	for _, c := range cases {
		got, total := s.listTracks(t, repo, userId, domain.LibraryQuery{Sort: c.sort, Limit: 100})
		expectStrings(t, "sort "+c.sort.String(), trackTitles(got), c.want)
		if total != 3 {
			t.Errorf("sort %s total = %d, want 3", c.sort, total)
		}
	}
}

func (s *libraryLensSuite) tracksTiedOnSortKeyOrderByIdDescending(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	tracks := lensAddAll(t, repo, userId, []lensTrack{
		{title: "Same", artist: "Artist 1", album: "One", year: new(2000), addedAt: s.at(-time.Hour)},
		{title: "SAME", artist: "Artist 2", album: "Two", year: new(2000), addedAt: s.at(-time.Hour)},
		{title: "same", artist: "Artist 3", album: "Three", year: new(2000), addedAt: s.at(-time.Hour)},
		{title: "Same", artist: "Artist 4", album: "Four", year: new(2000), addedAt: s.at(-time.Hour)},
	})
	want := idsDescending(tracks)

	for _, sort := range allSorts {
		got, _ := s.listTracks(t, repo, userId, domain.LibraryQuery{Sort: sort, Limit: 100})
		expectStrings(t, "sort "+sort.String(), trackIDStrings(got), want)
		expectPages(t, "sort "+sort.String(), want, 3, func(offset int) []string {
			page, _ := s.listTracks(t, repo, userId, domain.LibraryQuery{Sort: sort, Limit: 3, Offset: offset})
			return trackIDStrings(page)
		})
	}
}

func (s *libraryLensSuite) tracksPageWithExactTotal(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	for i, title := range []string{"Moon One", "Sun Two", "Moon Three", "Sun Four", "Moon Five"} {
		lensAdd(t, repo, userId, lensTrack{title: title, artist: "Artist", album: "Album", addedAt: s.at(time.Duration(-i) * time.Minute)})
	}

	cases := []struct {
		name          string
		search        string
		limit, offset int
		wantLen       int
		wantTotal     int
	}{
		{"unfiltered full page", "", 2, 0, 2, 5},
		{"unfiltered middle page", "", 2, 2, 2, 5},
		{"unfiltered short last page", "", 2, 4, 1, 5},
		{"unfiltered exact boundary", "", 5, 0, 5, 5},
		{"unfiltered limit above the total", "", 50, 0, 5, 5},
		{"unfiltered offset at the total", "", 2, 5, 0, 5},
		{"unfiltered past the end", "", 2, 10, 0, 5},
		{"search full page", "moon", 2, 0, 2, 3},
		{"search short last page", "moon", 2, 2, 1, 3},
		{"search exact boundary", "moon", 3, 0, 3, 3},
		{"search past the end", "moon", 2, 10, 0, 3},
		{"search no match", "nothing", 2, 0, 0, 0},
	}
	for _, c := range cases {
		got, total := s.listTracks(t, repo, userId, domain.LibraryQuery{Search: c.search, Sort: domain.SortRecent, Limit: c.limit, Offset: c.offset})
		if len(got) != c.wantLen || total != c.wantTotal {
			t.Errorf("%s: len=%d total=%d, want len=%d total=%d", c.name, len(got), total, c.wantLen, c.wantTotal)
		}
	}
}

func (s *libraryLensSuite) trackPagesWalkTheLibraryOnce(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	var tracks []*domain.Track
	for i := range 9 {
		tracks = append(tracks, lensAdd(t, repo, userId, lensTrack{
			title: "Song " + string(rune('A'+i)), artist: "Artist", album: "Album", addedAt: s.at(time.Duration(i) * time.Minute),
		}))
	}

	wantRecent := make([]string, len(tracks))
	wantAlphabetical := make([]string, len(tracks))
	for i, track := range tracks {
		wantRecent[len(tracks)-1-i] = track.ID().String()
		wantAlphabetical[i] = track.ID().String()
	}
	for sort, want := range map[domain.LibrarySort][]string{domain.SortRecent: wantRecent, domain.SortAlphabetical: wantAlphabetical} {
		expectPages(t, "sort "+sort.String(), want, 4, func(offset int) []string {
			page, total := s.listTracks(t, repo, userId, domain.LibraryQuery{Sort: sort, Limit: 4, Offset: offset})
			if total != len(tracks) {
				t.Errorf("sort %s offset %d total = %d, want %d", sort, offset, total, len(tracks))
			}
			return trackIDStrings(page)
		})
	}
}

func (s *libraryLensSuite) tracksSearchIsCaseInsensitiveAndLiteral(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "Concert 50% Discount", artist: "Promo", album: "Deals", addedAt: s.at(-4 * time.Hour)},
		{title: "Concert 5000 Seats", artist: "Venue", album: "Deals", addedAt: s.at(-3 * time.Hour)},
		{title: "Nightfall", artist: "The BEATLES", album: "Revolver", addedAt: s.at(-2 * time.Hour)},
		{title: "Under_score", artist: "Marks", album: "Symbols", addedAt: s.at(-time.Hour)},
		{title: "UnderXscore", artist: "Marks", album: "Symbols", addedAt: s.at(-30 * time.Minute)},
		{title: `Back\slash`, artist: "Marks", album: "Symbols", addedAt: s.at(-20 * time.Minute)},
	})

	cases := []struct {
		name   string
		search string
		want   []string
	}{
		{"artist, any case", "beatles", []string{"Nightfall"}},
		{"album, any case", "REVOLVER", []string{"Nightfall"}},
		{"title substring", "Concert", []string{"Concert 5000 Seats", "Concert 50% Discount"}},
		{"percent is literal", "50%", []string{"Concert 50% Discount"}},
		{"underscore is literal", "r_s", []string{"Under_score"}},
		{"backslash is literal", `k\s`, []string{`Back\slash`}},
		{"no match", "nonexistent", []string{}},
	}
	for _, c := range cases {
		got, total := s.listTracks(t, repo, userId, domain.LibraryQuery{Search: c.search, Sort: domain.SortRecent, Limit: 100})
		expectStrings(t, c.name, trackTitles(got), c.want)
		if total != len(c.want) {
			t.Errorf("%s: total = %d, want %d", c.name, total, len(c.want))
		}
	}
}

func (s *libraryLensSuite) tracksOfEmptyLibraryAreEmpty(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	for _, sort := range allSorts {
		for _, query := range []domain.LibraryQuery{{Sort: sort, Limit: 10}, {Sort: sort, Limit: 10, Offset: 5}, {Sort: sort, Limit: 10, Search: "x"}} {
			got, total := s.listTracks(t, repo, userId, query)
			if len(got) != 0 || total != 0 {
				t.Errorf("%+v: len=%d total=%d, want 0 and 0", query, len(got), total)
			}
		}
	}
}

func (s *libraryLensSuite) tracksAreIsolatedPerUser(t *testing.T) {
	repo := s.newRepo(t)
	mine, theirs := randomIDs.NewUserId(), randomIDs.NewUserId()
	lensAdd(t, repo, mine, lensTrack{title: "Mine Shared", artist: "Artist", album: "Album", addedAt: s.at(-time.Hour)})
	lensAdd(t, repo, theirs, lensTrack{title: "Theirs Shared", artist: "Artist", album: "Album", addedAt: s.at(-time.Minute)})
	lensAdd(t, repo, theirs, lensTrack{title: "Theirs Only", artist: "Other", album: "Other", addedAt: s.at(-2 * time.Minute)})

	got, total := s.listTracks(t, repo, mine, domain.LibraryQuery{Sort: domain.SortRecent, Limit: 100})
	expectStrings(t, "my tracks", trackTitles(got), []string{"Mine Shared"})
	if total != 1 {
		t.Errorf("my total = %d, want 1", total)
	}
	got, total = s.listTracks(t, repo, mine, domain.LibraryQuery{Search: "Theirs", Sort: domain.SortRecent, Limit: 100})
	if len(got) != 0 || total != 0 {
		t.Errorf("searching for their title: len=%d total=%d, want 0 and 0", len(got), total)
	}
}

func (s *libraryLensSuite) albumsSortByEachOrder(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "t1", artist: "Zed", album: "Avenue", year: new(1990), addedAt: s.at(-3 * time.Hour)},
		{title: "t2", artist: "Amy", album: "Zephyr", year: new(2010), addedAt: s.at(-time.Hour)},
		{title: "t3", artist: "Bob", album: "Melody", addedAt: s.at(-2 * time.Hour)},
	})

	cases := []struct {
		sort domain.LibrarySort
		want []string
	}{
		{domain.SortAlphabetical, []string{"Avenue", "Melody", "Zephyr"}},
		{domain.SortYear, []string{"Zephyr", "Avenue", "Melody"}},
		{domain.SortRecent, []string{"Zephyr", "Melody", "Avenue"}},
	}
	for _, c := range cases {
		expectStrings(t, "sort "+c.sort.String(), albumNames(s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: c.sort})), c.want)
	}
}

func (s *libraryLensSuite) tiedAlbumFixture(t *testing.T) (LibraryLensUnderTest, sharedids.UserId, []string) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	var keys []string
	for i := range 26 {
		artist := "Artist " + string(rune('A'+i))
		lensAdd(t, repo, userId, lensTrack{title: "t" + strconv.Itoa(i), artist: artist, album: "Greatest Hits", year: new(2000), addedAt: s.at(-time.Hour)})
		keys = append(keys, "greatest hits|||"+strings.ToLower(artist))
	}
	return repo, userId, keys
}

func (s *libraryLensSuite) albumsTiedOnSortKeyOrderByKey(t *testing.T) {
	repo, userId, want := s.tiedAlbumFixture(t)
	for _, sort := range allSorts {
		expectStrings(t, "sort "+sort.String(), albumKeys(s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: sort})), want)
		expectPages(t, "sort "+sort.String(), want, 4, func(offset int) []string {
			return albumKeys(s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: sort, Limit: 4, Offset: offset}))
		})
	}
}

func (s *libraryLensSuite) albumsPageByLimitAndOffset(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "l1", artist: "Ann", album: "Album One", addedAt: s.at(-3 * time.Hour)},
		{title: "l2", artist: "Ben", album: "Album Two", addedAt: s.at(-2 * time.Hour)},
		{title: "l3", artist: "Cal", album: "Album Three", addedAt: s.at(-time.Hour)},
	})

	expectThreeGroupPages(t, []string{"Album Three", "Album Two", "Album One"}, func(limit, offset int) []string {
		return albumNames(s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent, Limit: limit, Offset: offset}))
	})
}

func (s *libraryLensSuite) albumsWithoutLimitReturnEveryGroup(t *testing.T) {
	repo, userId, want := s.tiedAlbumFixture(t)
	expectStrings(t, "no limit", albumKeys(s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent})), want)
	expectStrings(t, "offset without limit", albumKeys(s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent, Offset: 20})), want[20:])
}

func (s *libraryLensSuite) albumsCoalesceVariants(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "one", artist: "The Beatles", album: "Revolver", addedAt: s.at(-3 * time.Hour)},
		{title: "two", artist: "THE BEATLES", album: "REVOLVER", year: new(1965), artwork: new("art-old"), addedAt: s.at(-2 * time.Hour)},
		{title: "three", artist: "the  beatles", album: "revolver ", year: new(1966), artwork: new("art-new"), addedAt: s.at(-90 * time.Minute)},
		{title: "four", artist: "the beatles", album: "Revolver", addedAt: s.at(-time.Hour)},
	})

	groups := s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent})
	if len(groups) != 1 {
		t.Fatalf("groups = %q, want one coalesced group", albumKeys(groups))
	}
	g := groups[0]
	if g.Key != "revolver|||the beatles" {
		t.Errorf("Key = %q, want revolver|||the beatles", g.Key)
	}
	if !strings.EqualFold(g.Album, "revolver") || !strings.EqualFold(g.Artist, "the beatles") {
		t.Errorf("Album/Artist = %q/%q, want a variant of Revolver / The Beatles", g.Album, g.Artist)
	}
	if g.TrackCount != 4 {
		t.Errorf("TrackCount = %d, want 4", g.TrackCount)
	}
	if !g.MostRecentAddedAt.Equal(s.at(-time.Hour)) {
		t.Errorf("MostRecentAddedAt = %v, want %v", g.MostRecentAddedAt, s.at(-time.Hour))
	}
	if g.ArtworkURL == nil || *g.ArtworkURL != "art-new" {
		t.Errorf("ArtworkURL = %v, want art-new, the latest known", g.ArtworkURL)
	}
	if g.Year == nil || *g.Year != 1966 {
		t.Errorf("Year = %v, want 1966, the latest known", g.Year)
	}
}

func (s *libraryLensSuite) albumsGroupByAlbumArtist(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "c1", artist: "Adele", album: "Now 100", albumArtist: new("Various Artists"), addedAt: s.at(-4 * time.Hour)},
		{title: "c2", artist: "Drake", album: "Now 100", albumArtist: new("Various Artists"), addedAt: s.at(-3 * time.Hour)},
		{title: "h1", artist: "Queen", album: "Greatest Hits", addedAt: s.at(-2 * time.Hour)},
		{title: "h2", artist: "ABBA", album: "Greatest Hits", addedAt: s.at(-time.Hour)},
	})

	groups := s.listAlbums(t, repo, userId, domain.LibraryQuery{Sort: domain.SortAlphabetical})
	expectStrings(t, "keys", albumKeys(groups), []string{"greatest hits|||abba", "greatest hits|||queen", "now 100|||various artists"})
	byKey := map[string]domain.AlbumGroup{}
	for _, g := range groups {
		byKey[g.Key] = g
	}
	now := byKey["now 100|||various artists"]
	if now.TrackCount != 2 || now.Artist != "Various Artists" {
		t.Errorf("Now 100 = %d tracks by %q, want 2 by Various Artists", now.TrackCount, now.Artist)
	}
	if abba := byKey["greatest hits|||abba"]; abba.TrackCount != 1 || abba.Artist != "ABBA" {
		t.Errorf("Greatest Hits by ABBA = %d tracks by %q, want 1 by ABBA", abba.TrackCount, abba.Artist)
	}
}

func (s *libraryLensSuite) albumsSearch(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "s1", artist: "Solo Artist", album: "Blue Skies", addedAt: s.at(-5 * time.Hour)},
		{title: "Hidden Gem", artist: "Session Player", album: "Compiled", albumArtist: new("Various Composers"), addedAt: s.at(-4 * time.Hour)},
		{title: "c1", artist: "Adele", album: "Now 100", albumArtist: new("Various Artists"), addedAt: s.at(-3 * time.Hour)},
		{title: "c2", artist: "Drake", album: "Now 100", albumArtist: new("Various Artists"), addedAt: s.at(-2 * time.Hour)},
		{title: "p1", artist: "Promo", album: "100% Hits", addedAt: s.at(-time.Hour)},
		{title: "p2", artist: "Promo", album: "100 Hits", addedAt: s.at(-30 * time.Minute)},
	})

	cases := []struct {
		name   string
		search string
		want   []string
	}{
		{"track artist", "solo", []string{"Blue Skies"}},
		{"album artist", "composers", []string{"Compiled"}},
		{"album, any case", "BLUE", []string{"Blue Skies"}},
		{"title is not searched", "gem", []string{}},
		{"percent is literal", "100%", []string{"100% Hits"}},
		{"no match", "nonexistent", []string{}},
	}
	for _, c := range cases {
		got := s.listAlbums(t, repo, userId, domain.LibraryQuery{Search: c.search, Sort: domain.SortRecent})
		expectStrings(t, c.name, albumNames(got), c.want)
	}

	counts := map[string]int{"various art": 2, "adele": 1, "drake": 1}
	for search, want := range counts {
		got := s.listAlbums(t, repo, userId, domain.LibraryQuery{Search: search, Sort: domain.SortRecent})
		if len(got) != 1 || got[0].Album != "Now 100" || got[0].TrackCount != want {
			t.Errorf("search %q = %+v, want Now 100 with %d matching tracks", search, got, want)
		}
	}
}

func (s *libraryLensSuite) albumsOfEmptyLibraryAreEmpty(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	for _, sort := range allSorts {
		for _, query := range []domain.LibraryQuery{{Sort: sort}, {Sort: sort, Limit: 5, Offset: 5}, {Sort: sort, Search: "x"}} {
			if got := s.listAlbums(t, repo, userId, query); len(got) != 0 {
				t.Errorf("%+v = %q, want none", query, albumKeys(got))
			}
		}
	}
}

func (s *libraryLensSuite) albumsAreIsolatedPerUser(t *testing.T) {
	repo := s.newRepo(t)
	mine, theirs := randomIDs.NewUserId(), randomIDs.NewUserId()
	lensAdd(t, repo, mine, lensTrack{title: "m1", artist: "Artist", album: "Shared", addedAt: s.at(-time.Hour)})
	lensAdd(t, repo, theirs, lensTrack{title: "t1", artist: "Artist", album: "Shared", addedAt: s.at(-time.Minute)})
	lensAdd(t, repo, theirs, lensTrack{title: "t2", artist: "Artist", album: "Shared", addedAt: s.at(-2 * time.Minute)})
	lensAdd(t, repo, theirs, lensTrack{title: "t3", artist: "Other", album: "Theirs", addedAt: s.at(-3 * time.Minute)})

	got := s.listAlbums(t, repo, mine, domain.LibraryQuery{Sort: domain.SortRecent})
	if len(got) != 1 || got[0].Album != "Shared" || got[0].TrackCount != 1 {
		t.Fatalf("my albums = %+v, want Shared with 1 track", got)
	}
	if !got[0].MostRecentAddedAt.Equal(s.at(-time.Hour)) {
		t.Errorf("MostRecentAddedAt = %v, want %v", got[0].MostRecentAddedAt, s.at(-time.Hour))
	}
	if found := s.listAlbums(t, repo, mine, domain.LibraryQuery{Search: "Theirs"}); len(found) != 0 {
		t.Errorf("searching for their album = %q, want none", albumKeys(found))
	}
}

func (s *libraryLensSuite) artistsSortByEachOrder(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "a1", artist: "Alpha Artist", album: "x1", year: new(1999), addedAt: s.at(-3 * time.Hour)},
		{title: "a2", artist: "Zeta Artist", album: "x2", year: new(1980), addedAt: s.at(-time.Hour)},
		{title: "a3", artist: "Mid Artist", album: "x3", year: new(2020), addedAt: s.at(-2 * time.Hour)},
	})

	cases := []struct {
		sort domain.LibrarySort
		want []string
	}{
		{domain.SortAlphabetical, []string{"Alpha Artist", "Mid Artist", "Zeta Artist"}},
		{domain.SortRecent, []string{"Zeta Artist", "Mid Artist", "Alpha Artist"}},
		{domain.SortYear, []string{"Zeta Artist", "Mid Artist", "Alpha Artist"}},
	}
	for _, c := range cases {
		expectStrings(t, "sort "+c.sort.String(), artistNames(s.listArtists(t, repo, userId, domain.LibraryQuery{Sort: c.sort})), c.want)
	}
}

func (s *libraryLensSuite) tiedArtistFixture(t *testing.T) (LibraryLensUnderTest, sharedids.UserId, []string) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	var keys []string
	for i := range 26 {
		artist := "Artist " + string(rune('A'+i))
		lensAdd(t, repo, userId, lensTrack{title: "t" + strconv.Itoa(i), artist: artist, album: "x" + strconv.Itoa(i), addedAt: s.at(-time.Hour)})
		keys = append(keys, strings.ToLower(artist))
	}
	return repo, userId, keys
}

func (s *libraryLensSuite) artistsTiedOnSortKeyOrderByKey(t *testing.T) {
	repo, userId, want := s.tiedArtistFixture(t)
	for _, sort := range []domain.LibrarySort{domain.SortRecent, domain.SortYear} {
		expectStrings(t, "sort "+sort.String(), artistKeys(s.listArtists(t, repo, userId, domain.LibraryQuery{Sort: sort})), want)
		expectPages(t, "sort "+sort.String(), want, 4, func(offset int) []string {
			return artistKeys(s.listArtists(t, repo, userId, domain.LibraryQuery{Sort: sort, Limit: 4, Offset: offset}))
		})
	}
}

func (s *libraryLensSuite) artistsPageByLimitAndOffset(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "r1", artist: "Ann", album: "a1", addedAt: s.at(-3 * time.Hour)},
		{title: "r2", artist: "Ben", album: "a2", addedAt: s.at(-2 * time.Hour)},
		{title: "r3", artist: "Cal", album: "a3", addedAt: s.at(-time.Hour)},
	})

	expectThreeGroupPages(t, []string{"Cal", "Ben", "Ann"}, func(limit, offset int) []string {
		return artistNames(s.listArtists(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent, Limit: limit, Offset: offset}))
	})
}

func (s *libraryLensSuite) artistsWithoutLimitReturnEveryGroup(t *testing.T) {
	repo, userId, want := s.tiedArtistFixture(t)
	expectStrings(t, "no limit", artistKeys(s.listArtists(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent})), want)
	expectStrings(t, "offset without limit", artistKeys(s.listArtists(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent, Offset: 20})), want[20:])
}

func (s *libraryLensSuite) artistsCoalesceVariants(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "one", artist: "Prince", album: "Purple", addedAt: s.at(-3 * time.Hour)},
		{title: "two", artist: "PRINCE", album: "Purple", artwork: new("art-old"), addedAt: s.at(-2 * time.Hour)},
		{title: "three", artist: "prince", album: "Purple", artwork: new("art-new"), addedAt: s.at(-90 * time.Minute)},
		{title: "four", artist: "Prince", album: "Purple", addedAt: s.at(-time.Hour)},
	})

	groups := s.listArtists(t, repo, userId, domain.LibraryQuery{Sort: domain.SortRecent})
	if len(groups) != 1 {
		t.Fatalf("groups = %q, want one coalesced group", artistKeys(groups))
	}
	g := groups[0]
	if g.Key != "prince" || !strings.EqualFold(g.Artist, "prince") {
		t.Errorf("Key/Artist = %q/%q, want prince and a variant of Prince", g.Key, g.Artist)
	}
	if g.TrackCount != 4 {
		t.Errorf("TrackCount = %d, want 4", g.TrackCount)
	}
	if !g.MostRecentAddedAt.Equal(s.at(-time.Hour)) {
		t.Errorf("MostRecentAddedAt = %v, want %v", g.MostRecentAddedAt, s.at(-time.Hour))
	}
	if g.ArtworkURL == nil || *g.ArtworkURL != "art-new" {
		t.Errorf("ArtworkURL = %v, want art-new, the latest known", g.ArtworkURL)
	}
}

func (s *libraryLensSuite) artistsSearch(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	lensAddAll(t, repo, userId, []lensTrack{
		{title: "n1", artist: "The BEATLES", album: "y1", addedAt: s.at(-5 * time.Hour)},
		{title: "n2", artist: "Rolling Stones", album: "y2", addedAt: s.at(-4 * time.Hour)},
		{title: "Beatles Cover", artist: "Tribute Band", album: "Beatles Songs", albumArtist: new("Beatles Fans"), addedAt: s.at(-3 * time.Hour)},
		{title: "n3", artist: "Under_Score", album: "y3", addedAt: s.at(-2 * time.Hour)},
		{title: "n4", artist: "UnderXScore", album: "y4", addedAt: s.at(-time.Hour)},
		{title: "n5", artist: "The BEATLES", album: "y5", addedAt: s.at(-30 * time.Minute)},
	})

	cases := []struct {
		name   string
		search string
		want   []string
	}{
		{"artist, any case", "beatles", []string{"The BEATLES"}},
		{"title, album and album artist are not searched", "cover", []string{}},
		{"underscore is literal", "r_s", []string{"Under_Score"}},
		{"no match", "nonexistent", []string{}},
	}
	for _, c := range cases {
		got := s.listArtists(t, repo, userId, domain.LibraryQuery{Search: c.search, Sort: domain.SortRecent})
		expectStrings(t, c.name, artistNames(got), c.want)
	}

	got := s.listArtists(t, repo, userId, domain.LibraryQuery{Search: "beatles"})
	if len(got) != 1 || got[0].TrackCount != 2 {
		t.Errorf("search beatles = %+v, want one group of the 2 matching tracks", got)
	}
}

func (s *libraryLensSuite) artistsOfEmptyLibraryAreEmpty(t *testing.T) {
	repo := s.newRepo(t)
	userId := randomIDs.NewUserId()
	for _, sort := range allSorts {
		for _, query := range []domain.LibraryQuery{{Sort: sort}, {Sort: sort, Limit: 5, Offset: 5}, {Sort: sort, Search: "x"}} {
			if got := s.listArtists(t, repo, userId, query); len(got) != 0 {
				t.Errorf("%+v = %q, want none", query, artistKeys(got))
			}
		}
	}
}

func (s *libraryLensSuite) artistsAreIsolatedPerUser(t *testing.T) {
	repo := s.newRepo(t)
	mine, theirs := randomIDs.NewUserId(), randomIDs.NewUserId()
	lensAdd(t, repo, mine, lensTrack{title: "m1", artist: "Shared Artist", album: "a", addedAt: s.at(-time.Hour)})
	lensAdd(t, repo, theirs, lensTrack{title: "t1", artist: "Shared Artist", album: "b", addedAt: s.at(-time.Minute)})
	lensAdd(t, repo, theirs, lensTrack{title: "t2", artist: "Their Artist", album: "c", addedAt: s.at(-2 * time.Minute)})

	got := s.listArtists(t, repo, mine, domain.LibraryQuery{Sort: domain.SortRecent})
	if len(got) != 1 || got[0].Artist != "Shared Artist" || got[0].TrackCount != 1 {
		t.Fatalf("my artists = %+v, want Shared Artist with 1 track", got)
	}
	if !got[0].MostRecentAddedAt.Equal(s.at(-time.Hour)) {
		t.Errorf("MostRecentAddedAt = %v, want %v", got[0].MostRecentAddedAt, s.at(-time.Hour))
	}
	if found := s.listArtists(t, repo, mine, domain.LibraryQuery{Search: "Their"}); len(found) != 0 {
		t.Errorf("searching for their artist = %q, want none", artistKeys(found))
	}
}
