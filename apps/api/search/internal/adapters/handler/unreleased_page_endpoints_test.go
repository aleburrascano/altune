package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
)

const (
	unreleasedChannel  = "UCr_iyUANcn9OX_yy9piYoLw"
	unreleasedPagePath = "/search/artists/" + unreleasedChannel + "/unreleased"
)

type scriptedUnreleased struct {
	view     unreleased.View
	items    []unreleased.Item
	err      error
	artists  []unreleased.Request
	searches []unreleased.SearchRequest
}

func (s *scriptedUnreleased) Artist(_ context.Context, req unreleased.Request) (unreleased.View, error) {
	s.artists = append(s.artists, req)
	return s.view, s.err
}

func (s *scriptedUnreleased) Search(_ context.Context, req unreleased.SearchRequest) ([]unreleased.Item, error) {
	s.searches = append(s.searches, req)
	return s.items, s.err
}

func unreleasedPageRouter(t *testing.T, viewer *scriptedUnreleased) chi.Router {
	t.Helper()
	h, err := handler.NewUnreleasedHandler(viewer, roomyLimit, findNow)
	if err != nil {
		t.Fatalf("NewUnreleasedHandler: %v", err)
	}
	r := chi.NewRouter()
	r.Use(discAsTestUser)
	h.Mount(r)
	return r
}

func savedLift() unreleased.Item {
	item := liftItem()
	item.Owns, item.Owned = true, album.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionReady}
	return item
}

func liftItem() unreleased.Item {
	link := unreleased.AudioLink{Provider: unreleased.AudioProviderYouTube, ExternalID: "aBcDeFgHiJk", URL: "https://www.youtube.com/watch?v=aBcDeFgHiJk"}
	item := unreleased.Item{Artist: "Radiohead", Song: unreleased.Song{
		Genius: 7, Title: "Lift", GeniusURL: "https://genius.com/Radiohead-lift-lyrics", CoverURL: "https://i.ytimg.com/vi/aBcDeFgHiJk/hqdefault.jpg",
		Released: unreleased.Date{Year: 1996, Month: 5}, Quality: "CD Quality", OpenURL: "https://pillows.su/f/1", OpenHost: "pillows.su",
		AudioLinks: []unreleased.AudioLink{link}, HasMedia: true, Sheet: true,
		Versions: []unreleased.Version{
			{Title: "Lift [V1]", Label: "V1", Quality: "Low Quality"},
			{Title: "Lift [V2]", Label: "V2", Quality: "CD Quality", OpenURL: "https://pillows.su/f/1", OpenHost: "pillows.su", AudioLinks: []unreleased.AudioLink{link}},
		},
	}}
	return item
}

func getUnreleased(t *testing.T, router chi.Router, path string) handler.UnreleasedPageResponse {
	t.Helper()
	rec := discServe(t, router, http.MethodGet, path, nil)
	discAssertStatus(t, rec, http.StatusOK)
	var body handler.UnreleasedPageResponse
	discDecodeJSON(t, rec, &body)
	return body
}

func TestUnreleased_AnswersEachSongWithItsBestVersionLinksAndVersions(t *testing.T) {
	viewer := &scriptedUnreleased{view: unreleased.View{Items: []unreleased.Item{liftItem()}, Count: 41, Pending: true}}

	body := getUnreleased(t, unreleasedPageRouter(t, viewer), unreleasedPagePath+"?limit=20&q=lift")

	if body.Count != 41 || !body.Pending || len(body.Items) != 1 {
		t.Fatalf("body = %+v, want one item of 41, pending", body)
	}
	s := body.Items[0]
	if s.Title != "Lift" || s.BestVersionTitle != "Lift [V2]" || s.IdentityKey != music.TrackIdentityKey("Lift [V2]", "Radiohead") ||
		s.GeniusURL != "https://genius.com/Radiohead-lift-lyrics" || s.ReleaseDate != "1996-05" || s.Quality != "CD Quality" || !s.HasMedia ||
		s.OpenURL != "https://pillows.su/f/1" || s.OpenHost != "pillows.su" || s.CoverURL != "https://i.ytimg.com/vi/aBcDeFgHiJk/hqdefault.jpg" || s.Owned != nil || s.ArtistName != "" {
		t.Errorf("song = %+v", s)
	}
	if len(s.AudioLinks) != 1 || s.AudioLinks[0].ExternalID != "aBcDeFgHiJk" || s.AudioLinks[0].URL != "https://www.youtube.com/watch?v=aBcDeFgHiJk" || len(s.Versions) != 2 || s.Versions[1].Label != "V2" || len(s.Versions[1].AudioLinks) != 1 {
		t.Errorf("links = %+v versions = %+v", s.AudioLinks, s.Versions)
	}
	if len(viewer.artists) != 1 || viewer.artists[0].Channel.ID() != unreleasedChannel || viewer.artists[0].Q != "lift" || viewer.artists[0].Listener != discTestUserId {
		t.Errorf("requests = %+v, want the channel, the query and the listener", viewer.artists)
	}
	if want, _ := unreleased.NewLimit(20); viewer.artists[0].Limit != want {
		t.Errorf("limit = %+v, want 20", viewer.artists[0].Limit)
	}
}

func TestUnreleased_WithoutALimitAsksForEverySong(t *testing.T) {
	viewer := &scriptedUnreleased{}

	getUnreleased(t, unreleasedPageRouter(t, viewer), unreleasedPagePath)

	if len(viewer.artists) != 1 || viewer.artists[0].Limit != unreleased.AllSongs {
		t.Errorf("requests = %+v, want every song", viewer.artists)
	}
}

func TestUnreleased_ASongTheListenerSavedAnswersItsLibraryIDAndStatus(t *testing.T) {
	item := savedLift()
	viewer := &scriptedUnreleased{view: unreleased.View{Items: []unreleased.Item{item}, Count: 1}}

	body := getUnreleased(t, unreleasedPageRouter(t, viewer), unreleasedPagePath)

	if len(body.Items) != 1 {
		t.Fatalf("items = %+v, want the saved song", body.Items)
	}
	if o := body.Items[0].Owned; o == nil || o.TrackID != core.OwnedTrackID(item.Owned.Track.String()) || o.Status != music.AcquisitionStatusReady {
		t.Errorf("owned = %+v, want the saved track, ready", o)
	}
}

func TestUnreleased_ABadChannelOrLimitIsAnInvalidParameter(t *testing.T) {
	router := unreleasedPageRouter(t, &scriptedUnreleased{})
	for _, path := range []string{
		"/search/artists/UCshort/unreleased",
		unreleasedPagePath + "?limit=0",
		unreleasedPagePath + "?limit=1001",
		unreleasedPagePath + "?limit=ten",
	} {
		rec := discServe(t, router, http.MethodGet, path, nil)
		assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_param")
	}
}

func TestUnreleased_AFailedStoreReadIsUnavailable(t *testing.T) {
	viewer := &scriptedUnreleased{err: fmt.Errorf("read the build: %w", unreleased.ErrStoreFailed)}
	router := unreleasedPageRouter(t, viewer)

	for _, path := range []string{unreleasedPagePath, "/search/unreleased?q=lift"} {
		rec := discServe(t, router, http.MethodGet, path, nil)
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: status = %d, want 503", path, rec.Code)
		}
	}
}

func TestUnreleasedSearch_AnswersEachHitWithItsArtist(t *testing.T) {
	viewer := &scriptedUnreleased{items: []unreleased.Item{savedLift()}}

	rec := discServe(t, unreleasedPageRouter(t, viewer), http.MethodGet, "/search/unreleased?q=lift", nil)
	discAssertStatus(t, rec, http.StatusOK)
	var body handler.UnreleasedHitsResponse
	discDecodeJSON(t, rec, &body)

	if len(body.Items) != 1 || body.Items[0].ArtistName != "Radiohead" || body.Items[0].Owned == nil ||
		body.Items[0].IdentityKey != music.TrackIdentityKey("Lift [V2]", "Radiohead") {
		t.Errorf("items = %+v, want Lift by Radiohead, saved", body.Items)
	}
	if len(viewer.searches) != 1 || viewer.searches[0].Q != "lift" || viewer.searches[0].Listener != discTestUserId {
		t.Errorf("searches = %+v, want the query and the listener", viewer.searches)
	}
}
