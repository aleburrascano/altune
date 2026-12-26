package ytmusic_test

import (
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type jsonObj = map[string]any

func ytmRun(text string) jsonObj { return jsonObj{"text": text} }

func ytmBrowseRun(text, browseID, pageType string) jsonObj {
	return jsonObj{"text": text, "navigationEndpoint": ytmBrowse(browseID, pageType)}
}

func ytmBrowse(browseID, pageType string) jsonObj {
	return jsonObj{"browseEndpoint": jsonObj{
		"browseId":                              browseID,
		"browseEndpointContextSupportedConfigs": jsonObj{"browseEndpointContextMusicConfig": jsonObj{"pageType": pageType}},
	}}
}

func ytmThumbs(urls ...string) jsonObj {
	thumbs := make([]any, 0, len(urls))
	for _, u := range urls {
		thumbs = append(thumbs, jsonObj{"url": u})
	}
	return jsonObj{"musicThumbnailRenderer": jsonObj{"thumbnail": jsonObj{"thumbnails": thumbs}}}
}

func ytmColumns(titleRun jsonObj, byline []any) []any {
	columns := []any{jsonObj{"musicResponsiveListItemFlexColumnRenderer": jsonObj{"text": jsonObj{"runs": []any{titleRun}}}}}
	if byline != nil {
		columns = append(columns, jsonObj{"musicResponsiveListItemFlexColumnRenderer": jsonObj{"text": jsonObj{"runs": byline}}})
	}
	return columns
}

func ytmPlayable(videoType, title, videoID string, byline []any, extra jsonObj) jsonObj {
	item := jsonObj{
		"overlay": jsonObj{"musicItemThumbnailOverlayRenderer": jsonObj{"content": jsonObj{"musicPlayButtonRenderer": jsonObj{
			"playNavigationEndpoint": jsonObj{"watchEndpoint": jsonObj{
				"watchEndpointMusicSupportedConfigs": jsonObj{"watchEndpointMusicConfig": jsonObj{"musicVideoType": videoType}},
			}},
		}}}},
		"flexColumns": ytmColumns(jsonObj{"text": title, "navigationEndpoint": jsonObj{"watchEndpoint": jsonObj{"videoId": videoID}}}, byline),
	}
	for k, v := range extra {
		item[k] = v
	}
	return jsonObj{"musicResponsiveListItemRenderer": item}
}

func ytmShelfPage(t *testing.T, items ...any) []byte {
	t.Helper()
	page := jsonObj{"contents": jsonObj{"tabbedSearchResultsRenderer": jsonObj{"tabs": []any{
		jsonObj{"tabRenderer": jsonObj{"content": jsonObj{"sectionListRenderer": jsonObj{"contents": []any{
			jsonObj{"musicShelfRenderer": jsonObj{"contents": items}},
		}}}}},
	}}}}
	body, err := json.Marshal(page)
	if err != nil {
		t.Fatalf("marshal page: %v", err)
	}
	return body
}

func servePage(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func mustQuery(t *testing.T, text string) find.Query {
	t.Helper()
	query, err := find.NewQuery(text)
	if err != nil {
		t.Fatalf("NewQuery: %v", err)
	}
	return query
}

func searchItem(t *testing.T, item any) find.Item {
	t.Helper()
	srv := servePage(t, ytmShelfPage(t, item))
	answer, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "q")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(answer.Items) != 1 {
		t.Fatalf("Search = %d items, want exactly the one item", len(answer.Items))
	}
	return answer.Items[0]
}

func TestLiveCatalog_Search_MarksItsPostsRetrySafe(t *testing.T) {
	srv := servePage(t, ytmShelfPage(t, ytmPlayable("MUSIC_VIDEO_TYPE_ATV", "Song", "v1", nil, nil)))
	marks := &contracttest.PostMarks{Next: &contracttest.RedirectTransport{TargetURL: srv.URL}}

	if _, err := askCatalog(t, liveCatalog(t, marks), "q"); err != nil {
		t.Fatalf("Search: %v", err)
	}

	marks.RequireEveryPostMarkedRetrySafe(t, 1)
}

func TestLiveCatalog_Search_TheLengthIsTheTrailingBylineRun(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"minutes seconds", "4:20", 260},
		{"hours", "1:02:03", 3723},
		{"empty", "", 0},
		{"view count not duration", "1.2M views", 0},
		{"zero", "0:00", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			byline := []any{ytmBrowseRun("Artist", "UCa", "MUSIC_PAGE_TYPE_ARTIST"), ytmRun(" • "), ytmRun(tt.in)}
			got := searchItem(t, ytmPlayable("MUSIC_VIDEO_TYPE_ATV", "Song", "v1", byline, nil))
			if got.Length.WholeSeconds() != tt.want {
				t.Errorf("duration run %q = %d, want %d", tt.in, got.Length.WholeSeconds(), tt.want)
			}
		})
	}
}

func TestLiveCatalog_Search_FindsTheExplicitBadgeAfterAnotherBadge(t *testing.T) {
	badge := func(icon string) jsonObj {
		return jsonObj{"musicInlineBadgeRenderer": jsonObj{"icon": jsonObj{"iconType": icon}}}
	}
	got := searchItem(t, ytmPlayable("MUSIC_VIDEO_TYPE_ATV", "Song", "v1", nil,
		jsonObj{"badges": []any{badge("MUSIC_LIVE_BADGE"), badge("MUSIC_EXPLICIT_BADGE")}}))

	if !got.Explicit {
		t.Error("explicit = false, want true for a track with the explicit badge second")
	}
}

func TestLiveCatalog_Search_MapsAMusicVideo(t *testing.T) {
	byline := []any{ytmBrowseRun("Underground Artist", "UCu", "MUSIC_PAGE_TYPE_ARTIST"), ytmRun(" • "), ytmRun("3:20")}
	got := searchItem(t, ytmPlayable("MUSIC_VIDEO_TYPE_OMV", "Obscure Track", "abc123", byline,
		jsonObj{"thumbnail": ytmThumbs("https://img/small", "https://img/large")}))

	if got.Kind != find.KindTrack || got.Title != "Obscure Track" {
		t.Errorf("item = %v %q, want the track Obscure Track", got.Kind, got.Title)
	}
	if len(got.Artists) != 1 || got.Artists[0] != "Underground Artist" {
		t.Errorf("Artists = %q, want Underground Artist", got.Artists)
	}
	if got.Image != "https://img/large" {
		t.Errorf("Image = %q, want the largest thumbnail", got.Image)
	}
	want := core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "abc123", URL: "https://music.youtube.com/watch?v=abc123"}
	if got.Source != want {
		t.Errorf("Source = %+v, want %+v", got.Source, want)
	}
	if got.Length.WholeSeconds() != 200 {
		t.Errorf("Length = %d, want 200", got.Length.WholeSeconds())
	}
}

func TestLiveCatalog_Search_FallsBackToThePlainThirdBylineRun(t *testing.T) {
	tests := []struct {
		name   string
		byline []any
		want   []string
	}{
		{"plain third run", []any{ytmRun("Song"), ytmRun(" • "), ytmRun("Plain Artist")}, []string{"Plain Artist"}},
		{"short runs", []any{ytmRun("Song"), ytmRun(" • ")}, nil},
		{"bare divider third run", []any{ytmRun("Song"), ytmRun(" • "), ytmRun(" • ")}, nil},
		{"no byline column", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchItem(t, ytmPlayable("MUSIC_VIDEO_TYPE_ATV", "Song", "v1", tt.byline, nil))
			if len(got.Artists) != len(tt.want) || len(tt.want) == 1 && got.Artists[0] != tt.want[0] {
				t.Errorf("Artists = %q, want %q", got.Artists, tt.want)
			}
			if got.Length.Known() {
				t.Errorf("Length = %d, want unknown without a duration run", got.Length.WholeSeconds())
			}
		})
	}
}
