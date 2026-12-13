package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"altune/api/shared/music"
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func servedItems(t *testing.T, results ...domain.SearchResult) []json.RawMessage {
	t.Helper()
	router := buildRelatedRouter(t, &fakeRelatedTracksProvider{results: results})
	rec := discServe(t, router, http.MethodGet, "/discovery/tracks/soundcloud/id-1/related", nil)
	discAssertStatus(t, rec, http.StatusOK)
	var body struct {
		Items []json.RawMessage `json:"items"`
	}
	discDecodeJSON(t, rec, &body)
	if len(body.Items) != len(results) {
		t.Fatalf("served %d items, want %d", len(body.Items), len(results))
	}
	return body.Items
}

func servedItem(t *testing.T, result domain.SearchResult) handler.SearchResultDTO {
	t.Helper()
	var dto handler.SearchResultDTO
	if err := json.Unmarshal(servedItems(t, result)[0], &dto); err != nil {
		t.Fatal(err)
	}
	return dto
}

func wireExtras(t *testing.T, dto handler.SearchResultDTO) map[string]any {
	t.Helper()
	raw, err := json.Marshal(dto.Extras)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func sameJSON(t *testing.T, got, want any) bool {
	t.Helper()
	g, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	w, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Equal(g, w)
}

const searchDTOTypedExtrasGolden = `[{"kind":"album","title":"Blue","subtitle":"Band","confidence":"high","result_signature":"album|blue|band","favorite_key":"band|blue","identity_key":"blue|band","sources":[{"provider":"deezer","external_id":"1","url":""},{"provider":"applemusic","external_id":"2","url":""}],"extras":{"record_type":"ep","track_count":5}},{"kind":"album","title":"Red","subtitle":"Band","confidence":"low","result_signature":"album|red|band","favorite_key":"band|red","identity_key":"red|band","sources":[{"provider":"deezer","external_id":"3","url":""}],"extras":{"record_type":"compile"}},{"kind":"artist","title":"Band","confidence":"low","result_signature":"artist|band|","favorite_key":"band","identity_key":"band","sources":[{"provider":"deezer","external_id":"4","url":""}],"extras":{"collapsed_artists":[{"title":"Band","subtitle":"","sources":[{"provider":"spotify","external_id":"5","url":"","Provider":"spotify","ExternalID":"5","URL":""}],"extras":{"mbid":"m1"}}]}}]`

func TestSearchResultToDTO_typedRecordTypeAndTierKeepWireBytes(t *testing.T) {
	dz := memory.NewResult(
		domain.ResultKindAlbum,
		"Blue",
		memory.WithSubtitle("Band"),
		memory.WithUPC("123"),
		memory.WithRecordType("ep"),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: "1"}}),
		memory.WithExtras(domain.Extras{GenreID: 1}),
	)
	am := memory.NewResult(
		domain.ResultKindAlbum,
		"Blue",
		memory.WithSubtitle("Band"),
		memory.WithUPC("123"),
		memory.WithTrackCount(5),
		memory.WithRecordType("album"),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderAppleMusic, ExternalID: "2"}}),
		memory.WithExtras(domain.Extras{UPC: "123"}),
	)
	solo := memory.NewResult(
		domain.ResultKindAlbum,
		"Red",
		memory.WithSubtitle("Band"),
		memory.WithRecordType("compile"),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: "3"}}),
	)
	primary := memory.NewResult(
		domain.ResultKindArtist,
		"Band",
		memory.WithPopularity(9),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: "4"}}),
		memory.WithExtras(domain.Extras{}),
	)
	dup := memory.NewResult(
		domain.ResultKindArtist,
		"Band",
		memory.WithPopularity(1),
		memory.WithArtistMBID("m1"),
		memory.WithResolutionTier(domain.StampResolutionTier(domain.EntityResolutionISRC)),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderSpotify, ExternalID: "5"}}),
	)

	results := make([]domain.SearchResult, 0, 3)
	for _, e := range service.Merge([][]domain.SearchResult{{dz, solo}, {am}}) {
		results = append(results, e.Result)
	}
	results = append(results, service.CollapseArtistDuplicates([]domain.SearchResult{primary, dup})...)

	got, err := json.Marshal(servedItems(t, results...))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != searchDTOTypedExtrasGolden {
		t.Errorf("search DTO JSON drifted.\n got: %s\nwant: %s", got, searchDTOTypedExtrasGolden)
	}
}

func TestProviderLink_SendsBothSpellingsWithEqualValues(t *testing.T) {
	link := handler.ProviderLink{Provider: domain.ProviderSpotify, ExternalID: "5", URL: "https://open.spotify.com/artist/5"}
	raw, err := json.Marshal(link)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]string
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire) != 6 {
		t.Fatalf("keys = %v, want the three snake case and the three Go-named keys", wire)
	}
	for current, legacy := range map[string]string{"provider": "Provider", "external_id": "ExternalID", "url": "URL"} {
		if wire[current] == "" || wire[current] != wire[legacy] {
			t.Errorf("%s = %q, %s = %q, want equal and non-empty", current, wire[current], legacy, wire[legacy])
		}
	}
}

func TestProviderLink_DecodesFromBothSpellings(t *testing.T) {
	raw, err := json.Marshal(handler.ProviderLink{Provider: domain.ProviderDeezer, ExternalID: "7", URL: "u"})
	if err != nil {
		t.Fatal(err)
	}
	var back handler.ProviderLink
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.Provider != domain.ProviderDeezer || back.ExternalID != "7" || back.URL != "u" {
		t.Errorf("decoded %+v", back)
	}
}

func TestSearchResultToDTO_FeaturedArtistsKeepTheKeysTheClientReads(t *testing.T) {
	full := domain.FeaturedArtist{Name: "Guest", MBID: "6b1c1b3e-0000-4000-8000-000000000001", DeezerID: 42, Role: domain.RoleFeatured}
	bare := domain.FeaturedArtist{Name: "X", Role: domain.RoleFeatured}
	dto := servedItem(t, memory.NewResult(domain.ResultKindTrack, "T", memory.WithExtras(domain.Extras{FeaturedArtists: []domain.FeaturedArtist{full, bare}})))

	body, err := json.Marshal(wireExtras(t, dto)["featured_artists"])
	if err != nil {
		t.Fatal(err)
	}
	const want = `[{"deezer_id":42,"mbid":"6b1c1b3e-0000-4000-8000-000000000001","name":"Guest","role":"featured"},{"name":"X","role":"featured"}]`
	if string(body) != want {
		t.Errorf("featured_artists = %s, want %s", body, want)
	}
}

func fillEveryField(v reflect.Value) {
	if v.Type() == reflect.TypeFor[music.TrackLength]() {
		v.Set(reflect.ValueOf(music.KnownTrackLength(1)))
		return
	}
	fillers := map[reflect.Kind]func(){
		reflect.String:  func() { v.SetString("x") },
		reflect.Int:     func() { v.SetInt(1) },
		reflect.Int64:   func() { v.SetInt(1) },
		reflect.Float64: func() { v.SetFloat(1) },
		reflect.Bool:    func() { v.SetBool(true) },
		reflect.Pointer: func() {
			v.Set(reflect.New(v.Type().Elem()))
			fillEveryField(v.Elem())
		},
		reflect.Slice: func() {
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
			if v.Type().Elem().Kind() != reflect.Struct {
				fillEveryField(v.Index(0))
			}
		},
		reflect.Struct: func() {
			for i := range v.NumField() {
				fillEveryField(v.Field(i))
			}
		},
	}
	if fill, ok := fillers[v.Kind()]; ok {
		fill()
	}
}

func TestSearchResultToDTO_EveryDomainExtrasFieldReachesTheWire(t *testing.T) {
	var extras domain.Extras
	fillEveryField(reflect.ValueOf(&extras).Elem())
	extras.ArtworkPath = domain.ArtworkPathIdentity

	dto := servedItem(t, memory.NewResult(domain.ResultKindTrack, "T", memory.WithExtras(extras)))

	retired := []string{
		"apple_digital_master", "artwork_path", "genre_id", "likes_count", "playback_count",
		"reposts_count", "resolution_tier", "top_pick", "upc",
	}
	wire := wireExtras(t, dto)
	for _, key := range retired {
		if _, present := wire[key]; present {
			t.Errorf("wire extras carry the retired key %q", key)
		}
	}
	if got, want := len(wire), reflect.TypeOf(extras).NumField()-len(retired); got != want {
		t.Errorf("wire extras carry %d keys, domain.Extras has %d fields and %d are retired", got, reflect.TypeOf(extras).NumField(), len(retired))
	}
}

func TestSearchResultToDTO_AlbumAndArtistCarryTheIdentityKeysTheLibraryFilterTakes(t *testing.T) {
	album := servedItem(t, memory.NewResult(domain.ResultKindAlbum, "Rumours", memory.WithSubtitle("Fleetwood Mac")))
	if want := music.AlbumIdentityKey("Rumours", "Fleetwood Mac"); album.IdentityKey != want || want != "rumours|fleetwood mac" {
		t.Errorf("album identity_key = %q, want %q", album.IdentityKey, want)
	}
	respelled := servedItem(t, memory.NewResult(domain.ResultKindAlbum, "RUMOURS", memory.WithSubtitle("fleetwood  mac")))
	if respelled.IdentityKey != album.IdentityKey {
		t.Errorf("respelled album identity_key = %q, want %q", respelled.IdentityKey, album.IdentityKey)
	}
	artist := servedItem(t, memory.NewResult(domain.ResultKindArtist, "Beyoncé"))
	if want := "beyonce"; artist.IdentityKey != want {
		t.Errorf("artist identity_key = %q, want %q", artist.IdentityKey, want)
	}
}

func TestSearchResultToDTO_TrackCarriesTheIdentityKeyAndAPlaylistDoesNot(t *testing.T) {
	track := servedItem(t, memory.NewResult(domain.ResultKindTrack, "Don't Stop (Remastered 2011)", memory.WithSubtitle("Fleetwood Mac")))
	if want := "dont stop|fleetwood mac"; track.IdentityKey != want {
		t.Errorf("track identity_key = %q, want %q", track.IdentityKey, want)
	}
	respelled := servedItem(t, memory.NewResult(domain.ResultKindTrack, "Dont Stop", memory.WithSubtitle("FLEETWOOD MAC")))
	if respelled.IdentityKey != track.IdentityKey {
		t.Errorf("respelled track identity_key = %q, want it equal to %q", respelled.IdentityKey, track.IdentityKey)
	}
	playlist := servedItem(t, memory.NewResult(domain.ResultKindPlaylist, "Mix"))
	if playlist.IdentityKey != "" {
		t.Errorf("playlist identity_key = %q, want it absent", playlist.IdentityKey)
	}
}

func TestSearchResultToDTO_FillsExtrasDurationFromTheResult(t *testing.T) {
	tests := []struct {
		name   string
		result domain.SearchResult
		want   int
	}{
		{"result duration fills a missing extra", memory.NewResult(domain.ResultKindTrack, "T", memory.WithDuration(226)), 226},
		{"no duration leaves the extra absent", memory.NewResult(domain.ResultKindTrack, "T"), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := servedItem(t, tt.result)
			_, present := wireExtras(t, dto)["duration"]
			if got := dto.Extras.Duration; got != tt.want || present != (tt.want != 0) {
				t.Errorf("extras.duration = %v (on the wire: %v), want %v", got, present, tt.want)
			}
		})
	}
}

func TestSearchResultToDTO_mbidKeyIsProjectedFromTheKindsTypedField(t *testing.T) {
	typed := memory.NewResult(
		0,
		"",
		memory.WithRecordingMBID("rec"),
		memory.WithReleaseMBID("rel"),
		memory.WithReleaseGroupMBID("rg"),
		memory.WithArtistMBID("art"),
	)
	cases := []struct {
		kind domain.ResultKind
		want string
	}{
		{domain.ResultKindTrack, "rec"},
		{domain.ResultKindAlbum, "rg"},
		{domain.ResultKindArtist, "art"},
	}
	for _, c := range cases {
		t.Run(c.kind.String(), func(t *testing.T) {
			r := typed
			r.Kind = c.kind
			r.Title = "T"

			dto := servedItem(t, r)

			if got := string(dto.Extras.MBID); got != c.want {
				t.Errorf("extras.mbid = %v, want %q", got, c.want)
			}
		})
	}
}

func TestSearchResultToDTO_AMergedCleanEditSendsExplicitFalseOnTheWire(t *testing.T) {
	clean := memory.NewResult(
		domain.ResultKindTrack,
		"Been Waiting!",
		memory.WithSubtitle("Autumn!"),
		memory.WithISRCCode("QM42K1903228"),
		memory.WithDuration(123),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderDeezer, ExternalID: "642332252"}}),
		memory.WithExplicit(domain.BoolPtr(false)),
	)
	unknown := memory.NewResult(
		domain.ResultKindTrack,
		"Been Waiting!",
		memory.WithSubtitle("Autumn!"),
		memory.WithISRCCode("QM42K1903228"),
		memory.WithDuration(123),
		memory.WithSources([]domain.ProviderLink{{Provider: domain.ProviderSpotify, ExternalID: "s1"}}),
	)
	for i, groups := range [][][]domain.SearchResult{{{clean}, {unknown}}, {{unknown}, {clean}}} {
		entities := service.Merge(groups)
		if len(entities) != 1 {
			t.Fatalf("order %d: got %d entities, want one merged track", i, len(entities))
		}
		raw := servedItems(t, entities[0].Result)[0]
		var wire struct {
			Extras map[string]json.RawMessage `json:"extras"`
		}
		if err := json.Unmarshal(raw, &wire); err != nil {
			t.Fatal(err)
		}
		if got := string(wire.Extras["explicit"]); got != "false" {
			t.Errorf("order %d: wire extras.explicit = %q, want false in %s", i, got, raw)
		}
	}
}

func TestSearchResultToDTO_AnUnknownExplicitLeavesTheWireKeyAbsent(t *testing.T) {
	raw := servedItems(t, memory.NewResult(domain.ResultKindTrack, "T"))[0]
	var wire struct {
		Extras map[string]json.RawMessage `json:"extras"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if got, present := wire.Extras["explicit"]; present {
		t.Errorf("wire extras.explicit = %s, want the key absent when no provider knows", got)
	}
}

func documentedPayloadKinds(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "openapi.json"))
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				Payload struct {
					Properties map[string]struct {
						Type string `json:"type"`
					} `json:"properties"`
				} `json:"EventPayloadDTO"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse the spec: %v", err)
	}
	kinds := map[string]string{}
	for key, prop := range spec.Components.Schemas.Payload.Properties {
		kinds[key] = prop.Type
	}
	return kinds
}

func TestSpecPayload_TheServerAcceptsEachDocumentedKeyOnlyAsItsDocumentedKind(t *testing.T) {
	documented := documentedPayloadKinds(t)
	if len(documented) == 0 {
		t.Fatal("the spec documents no payload key")
	}
	values := map[string]any{"string": "x", "number": 1, "boolean": true, "null": nil}
	for key, kind := range documented {
		var accepted []string
		for name, value := range values {
			router := buildEventRouter(t, &recordingEventStore{})
			body := map[string]any{"type": "play", "event_id": mobileOutboxEventID, "payload": map[string]any{key: value}}
			rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))
			if rec.Code == http.StatusNoContent {
				accepted = append(accepted, name)
			}
		}
		sort.Strings(accepted)
		if len(accepted) != 1 || accepted[0] != kind {
			t.Errorf("payload key %s: the spec says %q, the server accepts %v", key, kind, accepted)
		}
	}
}
