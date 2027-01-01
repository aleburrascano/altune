package find_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/shared/music"
	"testing"
)

func mustQuery(t *testing.T, text string) find.Query {
	t.Helper()
	query, err := find.NewQuery(text)
	if err != nil {
		t.Fatalf("NewQuery(%q): %v", text, err)
	}
	return query
}

func youtube(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://music.youtube.com/watch?v=" + id}
}

func track(id, title, artist string, seconds float64) find.Item {
	return find.Item{Kind: find.KindTrack, Title: title, Artists: []string{artist}, Length: music.KnownTrackLength(seconds), Source: youtube(id)}
}

func album(id, title, artist string, release core.RecordType) find.Item {
	return find.Item{Kind: find.KindAlbum, Title: title, Artists: []string{artist}, Release: release, Source: youtube(id)}
}

func artist(id, name string) find.Item {
	return find.Item{Kind: find.KindArtist, Title: name, Source: youtube(id)}
}

func joined(t *testing.T, items ...find.Item) []find.Result {
	t.Helper()
	return find.Join(find.Answer{Query: mustQuery(t, "anything"), Items: items}).Results
}

func sourceIDs(result find.Result) []core.ProviderExternalID {
	ids := make([]core.ProviderExternalID, len(result.Sources))
	for i, source := range result.Sources {
		ids[i] = source.ExternalID
	}
	return ids
}

func TestJoin_ASongAndItsVideoWithLengthsWithinFiveSecondsAreOneResult(t *testing.T) {
	results := joined(t, track("song", "Halo", "Beyoncé", 261), track("video", "Halo", "Beyoncé", 264))

	if len(results) != 1 {
		t.Fatalf("Join = %d results, want 1", len(results))
	}
	if got := sourceIDs(results[0]); len(got) != 2 || got[0] != "song" || got[1] != "video" {
		t.Errorf("sources = %v, want [song video]", got)
	}
}

func TestJoin_TheSameTitleAndArtistWithLengthsAMinuteApartStayTwoResults(t *testing.T) {
	results := joined(t, track("short", "Halo", "Beyoncé", 200), track("long", "Halo", "Beyoncé", 260))

	if len(results) != 2 {
		t.Errorf("Join = %d results, want 2", len(results))
	}
}

func TestJoin_AFeatureCreditInTheTitleDoesNotKeepCopiesApart(t *testing.T) {
	credited := track("credited", "Halo (feat. Someone)", "Beyoncé", 0)

	results := joined(t, track("plain", "Halo", "Beyoncé", 261), credited)

	if len(results) != 1 {
		t.Errorf("Join = %d results, want 1", len(results))
	}
}

func TestJoin_TheSameSourceListedTwiceIsOneResult(t *testing.T) {
	results := joined(t, track("same", "Halo", "Beyoncé", 200), track("same", "Halo (Live)", "Beyoncé", 300))

	if len(results) != 1 {
		t.Fatalf("Join = %d results, want 1", len(results))
	}
	if got := sourceIDs(results[0]); len(got) != 1 {
		t.Errorf("sources = %v, want the one source once", got)
	}
}

func TestJoin_AnAlbumAndASingleOfOneTitleStayApart(t *testing.T) {
	results := joined(t, album("lp", "Lemonade", "Beyoncé", core.RecordTypeAlbum), album("one", "Lemonade", "Beyoncé", core.RecordTypeSingle))

	if len(results) != 2 {
		t.Errorf("Join = %d results, want 2", len(results))
	}
}

func TestJoin_TwoAlbumsOfOneTitleAndArtistAreOneResult(t *testing.T) {
	results := joined(t, album("a", "Lemonade", "Beyoncé", core.RecordTypeAlbum), album("b", "Lemonade", "Beyoncé", core.RecordTypeAlbum))

	if len(results) != 1 {
		t.Errorf("Join = %d results, want 1", len(results))
	}
}

func TestJoin_TwoArtistsOfOneNameFromOneSourceStayApart(t *testing.T) {
	results := joined(t, artist("UC1", "Nirvana"), artist("UC2", "Nirvana"))

	if len(results) != 2 {
		t.Errorf("Join = %d results, want 2", len(results))
	}
}

func TestJoin_AccentsAndCaseDoNotKeepCopiesApart(t *testing.T) {
	results := joined(t, track("a", "Halo", "Beyoncé", 261), track("b", "HALO", "BEYONCE", 261))

	if len(results) != 1 {
		t.Errorf("Join = %d results, want 1", len(results))
	}
}

func TestJoin_TheSameTitleByAnotherArtistStaysApart(t *testing.T) {
	results := joined(t, track("a", "Halo", "Beyoncé", 261), track("b", "Halo", "Depeche Mode", 261))

	if len(results) != 2 {
		t.Errorf("Join = %d results, want 2", len(results))
	}
}

func TestJoin_AJoinedResultKeepsTheFirstCopysTitleAndFillsWhatItLacks(t *testing.T) {
	first := track("song", "Halo", "Beyoncé", 0)
	second := track("video", "HALO", "Beyoncé", 261)
	second.Image = "https://i.ytimg.com/halo.jpg"

	results := joined(t, first, second)

	if len(results) != 1 {
		t.Fatalf("Join = %d results, want 1", len(results))
	}
	got := results[0]
	if got.Title != "Halo" || got.Image != "https://i.ytimg.com/halo.jpg" || got.Length.WholeSeconds() != 261 {
		t.Errorf("result = title %q, image %q, length %d; want Halo, the second copy's image, 261", got.Title, got.Image, got.Length.WholeSeconds())
	}
}
