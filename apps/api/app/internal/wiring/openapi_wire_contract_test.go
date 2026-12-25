package wiring_test

import (
	authsurface "altune/api/auth/authtest"
	"altune/api/platform/auth/authtest"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/apispec/apispectest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/jsoncontract"
	"altune/api/shared/timingtest"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const openAPISpecPath = "../../../openapi.json"

func acquisitionRouter(t *testing.T) *chi.Mux {
	t.Helper()
	cfg := jwksConfig(t)
	cfg.YtDLPEnabled = true
	return productionRouterFor(t, cfg)
}

func TestWire_OpenAPISpec(t *testing.T) {
	t.Parallel()
	r := acquisitionRouter(t)

	spec := buildProductionSpec(t, r)

	jsoncontract.AssertExactFile(t, openAPISpecPath, spec)
}

const authMount = "/auth/v1"

func buildProductionSpec(t *testing.T, r chi.Router) []byte {
	t.Helper()
	surface := chi.NewRouter()
	surface.Mount(authMount, authsurface.SpecRoutes())
	surface.Mount("/", r)
	spec, err := apispec.Build(surface, authtest.ErrorCodes()...)
	if err != nil {
		t.Fatalf("Build the spec of the production router: %v", err)
	}
	return spec
}

type errorCodeEnums struct {
	Components struct {
		Schemas map[string]struct {
			Enum       []string `json:"enum"`
			Properties map[string]struct {
				Enum []string `json:"enum"`
			} `json:"properties"`
		} `json:"schemas"`
	} `json:"components"`
}

func TestWire_EveryErrorCodeTheSpecDeclaresIsInTheCatalog(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(openAPISpecPath)
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var doc errorCodeEnums
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	spellings := map[string]bool{}
	for _, code := range apierror.Catalog() {
		for _, spelling := range code.Spellings() {
			spellings[spelling] = true
		}
	}
	enums := map[string][]string{
		"Problem.code":     doc.Components.Schemas["Problem"].Properties["code"].Enum,
		"ContentFetchCode": doc.Components.Schemas["ContentFetchCode"].Enum,
	}
	for name, values := range enums {
		if len(values) == 0 {
			t.Errorf("%s lists no code, so this check would pass without checking anything", name)
		}
		for _, value := range values {
			if !spellings[value] {
				t.Errorf("%s lists %q, which is no spelling of a catalog code", name, value)
			}
		}
	}
}

func TestWire_EveryOperationTheSpecSaysNeedsAuthRefusesARequestWithNoToken(t *testing.T) {
	t.Parallel()
	r := acquisitionRouter(t)

	apispectest.RefusesWithoutAToken(t, r, buildProductionSpec(t, r), authMount+"/")
}

type replayWorld struct {
	t      *testing.T
	router http.Handler
	pool   *pgxpool.Pool
	token  string
	user   uuid.UUID
	seen   map[string][]int
	sign   func(uuid.UUID) string

	watched map[string]func() string
	moved   map[string]bool

	openEvent string
}

func (w *replayWorld) another() *replayWorld {
	user := ids.Real()
	next := &replayWorld{t: w.t, router: w.router, pool: w.pool, user: user, token: w.sign(user), seen: w.seen, sign: w.sign, watched: w.watched, moved: w.moved}
	w.t.Cleanup(next.forgetUser)
	return next
}

func (w *replayWorld) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	key := req.Method + " " + req.URL.RequestURI()
	state, watching := w.watched[key]
	firstCall := watching && len(w.seen[key]) == 0
	var before string
	if firstCall {
		before = state()
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	if firstCall {
		w.moved[key] = state() != before
	}
	w.seen[key] = append(w.seen[key], rec.Code)
	maps.Copy(rw.Header(), rec.Header())
	rw.WriteHeader(rec.Code)
	_, _ = rw.Write(rec.Body.Bytes())
}

func (w *replayWorld) headers() http.Header {
	return http.Header{
		"Authorization":        {"Bearer " + w.token},
		"Content-Type":         {"application/json"},
		"X-Altune-Platform":    {"web"},
		"X-Altune-App-Version": {"1.2.3"},
	}
}

func (w *replayWorld) setup(method, path, body string) map[string]any {
	w.t.Helper()
	req := httptest.NewRequestWithContext(w.t.Context(), method, path, strings.NewReader(body))
	req.Header = w.headers()
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	if rec.Code >= http.StatusMultipleChoices {
		w.t.Fatalf("setup %s %s = %d %s", method, path, rec.Code, rec.Body)
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func (w *replayWorld) track(title string) string {
	w.t.Helper()
	made := w.setup(http.MethodPost, "/v1/tracks", `{"title":"`+title+`","artist":"Replay Artist"}`)
	id, _ := made["id"].(string)
	if id == "" {
		w.t.Fatalf("created track %q has no id: %v", title, made)
	}
	return id
}

func (w *replayWorld) mine(query string, args ...any) func() string {
	return w.state(query, append([]any{w.user}, args...)...)
}

func (w *replayWorld) state(query string, args ...any) func() string {
	return func() string {
		rows, err := w.pool.Query(w.t.Context(), query, args...)
		if err != nil {
			w.t.Fatalf("read state %q: %v", query, err)
		}
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			w.t.Fatalf("collect state %q: %v", query, err)
		}
		return strings.Join(lines, "\n")
	}
}

func (w *replayWorld) setStatus(track, status string) {
	w.t.Helper()
	if _, err := w.pool.Exec(w.t.Context(), `UPDATE tracks SET acquisition_status = $2 WHERE id = $1::uuid`, track, status); err != nil {
		w.t.Fatalf("set the status of track %s: %v", track, err)
	}
}

const featuredSongSearch = `{"contents":{"tabbedSearchResultsRenderer":{"tabs":[{"tabRenderer":{"content":{"sectionListRenderer":{"contents":[{"musicShelfRenderer":{"contents":[{"musicResponsiveListItemRenderer":{` +
	`"overlay":{"musicItemThumbnailOverlayRenderer":{"content":{"musicPlayButtonRenderer":{"playNavigationEndpoint":{"watchEndpoint":{"videoId":"rplyAudio01","watchEndpointMusicSupportedConfigs":{"watchEndpointMusicConfig":{"musicVideoType":"MUSIC_VIDEO_TYPE_ATV"}}}}}}}},` +
	`"flexColumns":[{"musicResponsiveListItemFlexColumnRenderer":{"text":{"runs":[{"text":"Audio","navigationEndpoint":{"watchEndpoint":{"videoId":"rplyAudio01"}}}]}}},` +
	`{"musicResponsiveListItemFlexColumnRenderer":{"text":{"runs":[{"text":"Song"},{"text":" • "},` +
	`{"text":"Replay Artist","navigationEndpoint":{"browseEndpoint":{"browseId":"UCreplayartist0000000001","browseEndpointContextSupportedConfigs":{"browseEndpointContextMusicConfig":{"pageType":"MUSIC_PAGE_TYPE_ARTIST"}}}}},{"text":" & "},` +
	`{"text":"Guest Artist","navigationEndpoint":{"browseEndpoint":{"browseId":"UCguestartist00000000001","browseEndpointContextSupportedConfigs":{"browseEndpointContextMusicConfig":{"pageType":"MUSIC_PAGE_TYPE_ARTIST"}}}}},` +
	`{"text":" • "},{"text":"3:00"}]}}}]}}]}}]}}}}]}}}`

type featuredDeezer struct{}

func (featuredDeezer) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == "music.youtube.com" && strings.HasSuffix(req.URL.Path, "/search") {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(featuredSongSearch)),
			Request:    req,
		}, nil
	}
	if req.URL.Host != "api.deezer.com" {
		return nil, errors.New("test transport: provider egress refused")
	}
	body := `{"data":[]}`
	switch {
	case strings.HasPrefix(req.URL.Path, "/search/"):
		body = `{"data":[{"id":424242,"title":"Audio","artist":{"id":1,"name":"Replay Artist"},"album":{"id":2,"title":"Replay Album"}}]}`
	case req.URL.Path == "/track/424242":
		body = `{"contributors":[{"id":1,"name":"Replay Artist","role":"Main"},{"id":77,"name":"Guest Artist","role":"Featured"}]}`
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

func holdEveryAcquisitionJob(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, statement := range []string{
		`CREATE FUNCTION hold_acquisition_job() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.available_at IS NOT NULL THEN
				NEW.available_at := now() + interval '1 day';
			END IF;
			RETURN NEW;
		END $$`,
		`CREATE TRIGGER hold_acquisition_job BEFORE INSERT OR UPDATE ON download_jobs
			FOR EACH ROW EXECUTE FUNCTION hold_acquisition_job()`,
	} {
		if _, err := pool.Exec(t.Context(), statement); err != nil {
			t.Fatalf("hold the acquisition jobs so no worker claims one: %v", err)
		}
	}
}

func (w *replayWorld) setReady(track string) {
	w.t.Helper()
	if _, err := w.pool.Exec(w.t.Context(), `UPDATE tracks SET acquisition_status = 'ready', audio_ref = 'replay/' || id::text || '.mp3' WHERE id = $1::uuid`, track); err != nil {
		w.t.Fatalf("make track %s ready: %v", track, err)
	}
}

func (w *replayWorld) forgetUser() {
	ctx := timingtest.CleanupContext(w.t)
	for _, statement := range []string{
		`DELETE FROM search_events WHERE user_id = $1`,
		`DELETE FROM search_history WHERE user_id = $1`,
		`DELETE FROM search_history_cleared WHERE user_id = $1`,
		`DELETE FROM search_favorites WHERE user_id = $1`,
		`DELETE FROM playback_queue_state WHERE user_id = $1`,
		`DELETE FROM client_events WHERE user_id = $1`,
		`DELETE FROM playlists WHERE user_id = $1`,
		`DELETE FROM tracks WHERE user_id = $1`,
	} {
		if _, err := w.pool.Exec(ctx, statement, w.user); err != nil {
			w.t.Errorf("clean up %q: %v", statement, err)
		}
	}
	if w.openEvent == "" {
		return
	}
	if _, err := w.pool.Exec(ctx, `DELETE FROM open_client_events WHERE event_id = $1::uuid`, w.openEvent); err != nil {
		w.t.Errorf("clean up the open event: %v", err)
	}
}

func (w *replayWorld) replay(target, body string, state func() string) apispectest.Replay {
	return apispectest.Replay{Target: target, Header: w.headers(), Body: []byte(body), State: state}
}

func ids3(a ...string) string {
	return `["` + strings.Join(a, `","`) + `"]`
}

func TestWire_EveryWriteTheSpecCallsNaturalOrKeyedGivesTheSameResultWhenRepeated(t *testing.T) {
	dbtest.RequireIntegration(t)
	fixture := newJWKSFixture(t)
	fixture.cfg.YtDLPEnabled = true
	pool := migratedDatabasePool(t)
	holdEveryAcquisitionJob(t, pool)
	router := assembledRouterOver(t, fixture.cfg, pool, featuredDeezer{})
	user := ids.Real()
	sign := func(who uuid.UUID) string { return signedToken(t, fixture.key, who) }
	w := &replayWorld{t: t, router: router, pool: pool, user: user, token: sign(user), seen: map[string][]int{}, sign: sign, watched: map[string]func() string{}, moved: map[string]bool{}}
	spec, err := apispec.Build(router, authtest.ErrorCodes()...)
	if err != nil {
		t.Fatalf("Build the spec of the production router: %v", err)
	}
	t.Cleanup(func() { w.forgetUser() })

	audioTrack, deleteTrack, numberTrack, recoverTrack, reacquireTrack, retryTrack := w.track("Audio"), w.track("Delete"), w.track("Number"), w.track("Recover"), w.track("Reacquire"), w.track("Retry")
	a, b, c, d, e := w.track("A"), w.track("B"), w.track("C"), w.track("D"), w.track("E")
	deletePlaylist := w.setup(http.MethodPost, "/v1/playlists", `{"name":"Delete me"}`)["id"].(string)
	renamePlaylist := w.setup(http.MethodPost, "/v1/playlists", `{"name":"Rename me"}`)["id"].(string)
	tracksPlaylist := w.setup(http.MethodPost, "/v1/playlists", `{"name":"Tracks"}`)["id"].(string)
	w.setup(http.MethodPost, "/v1/playlists/"+tracksPlaylist+"/tracks/batch", `{"track_ids":`+ids3(a, b, c)+`}`)
	w.setup(http.MethodPut, "/v1/discovery/favorites", `{"kind":"artist","title":"Delete Me"}`)
	w.setup(http.MethodPost, "/v1/discovery/search-history", `{"query":"seed query"}`)
	w.setup(http.MethodPut, "/v1/playback/queue-state", `{"track_ids":`+ids3(a, b)+`,"natural_order":`+ids3(a, b)+`,"current_index":0,"position_ms":0,"repeat_mode":"off","shuffled":false}`)
	w.setStatus(retryTrack, "failed")
	w.setReady(reacquireTrack)
	w.setReady(recoverTrack)
	searcher := w.another()
	searcher.setup(http.MethodPut, "/v1/search/favorites", `{"kind":"artist","title":"Delete Me"}`)
	searcher.setup(http.MethodPost, "/v1/search/history", `{"query":"seed query"}`)
	eraser := w.another()
	eraser.setup(http.MethodPut, "/v1/playback/queue-state", `{"track_ids":`+ids3(a)+`,"natural_order":`+ids3(a)+`,"current_index":0,"position_ms":0,"repeat_mode":"off","shuffled":false}`)

	catalog := w.mine(`SELECT row_to_json(t)::text FROM tracks t WHERE t.user_id = $1 ORDER BY t.id`)
	jobQueue := w.mine(`SELECT row_to_json(j)::text FROM download_jobs j JOIN tracks t ON t.id = j.track_id WHERE t.user_id = $1 ORDER BY 1`)
	admissions := w.mine(`SELECT row_to_json(c)::text FROM download_cooldowns c JOIN tracks t ON t.id = c.track_id WHERE t.user_id = $1 ORDER BY 1`)
	outcomes := w.mine(`SELECT row_to_json(o)::text FROM download_outcomes o JOIN tracks t ON t.id = o.track_uuid WHERE t.user_id = $1 ORDER BY 1`)
	featured := w.mine(`SELECT row_to_json(x)::text FROM (SELECT f.track_id, a.* FROM track_featured_artists f JOIN featured_artists a ON a.id = f.featured_artist_id JOIN tracks t ON t.id = f.track_id WHERE t.user_id = $1) x ORDER BY 1`)
	catalogAndJobs := func() string {
		return strings.Join([]string{catalog(), jobQueue(), admissions(), outcomes(), featured()}, "\n--\n")
	}
	playlistRows := func(id string) func() string {
		return w.mine(`SELECT p.name || ':' || COALESCE(pt.position::text, '') || ':' || COALESCE(pt.track_id::text, '') FROM playlists p LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id WHERE p.user_id = $1 AND p.id = $2::uuid ORDER BY pt.position`, id)
	}
	eventID, correlationID := ids.Real().String(), ids.Real().String()
	w.openEvent = eventID
	telemetryBody := func(kind string) string {
		return `{"type":"` + kind + `","event_id":"` + eventID + `","correlation_id":"` + correlationID + `","payload":{}}`
	}
	open := w.replay("/v1/public/telemetry/events", telemetryBody("signin_submitted"), w.state(`SELECT count(*)::text FROM open_client_events WHERE event_id = $1::uuid`, eventID))
	open.Header = http.Header{"Content-Type": {"application/json"}, "X-Altune-Platform": {"web"}, "X-Altune-App-Version": {"1.2.3"}}

	replays := map[string]apispectest.Replay{}
	add := func(method, template, target, body string, state func() string) {
		replays[method+" "+template] = w.replay(target, body, state)
	}
	favorites := w.mine(`SELECT title FROM search_favorites WHERE user_id = $1 ORDER BY title`)
	history := w.mine(`SELECT query FROM search_history WHERE user_id = $1 ORDER BY query`)
	queue := w.mine(`SELECT track_ids::text || current_idx || ':' || position_ms || repeat_mode FROM playback_queue_state WHERE user_id = $1 AND erased_at IS NULL`)
	playlists := w.mine(`SELECT name FROM playlists WHERE user_id = $1 ORDER BY name`)
	tracksPath := "/v1/playlists/" + tracksPlaylist + "/tracks"
	add(http.MethodPost, "/v1/audio-urls", "/v1/audio-urls", `{"track_ids":`+ids3(audioTrack)+`}`, catalogAndJobs)
	add(http.MethodPost, "/v1/discovery/events", "/v1/discovery/events", `{"type":"search_failed","event_id":"`+ids.Real().String()+`","payload":{}}`, w.mine(`SELECT count(*)::text FROM search_events WHERE user_id = $1`))
	add(http.MethodDelete, "/v1/discovery/favorites", "/v1/discovery/favorites", `{"kind":"artist","title":"Delete Me"}`, favorites)
	add(http.MethodPut, "/v1/discovery/favorites", "/v1/discovery/favorites", `{"kind":"artist","title":"Add Me"}`, favorites)
	add(http.MethodDelete, "/v1/discovery/search-history", "/v1/discovery/search-history", ``, history)
	add(http.MethodPost, "/v1/discovery/search-history", "/v1/discovery/search-history", `{"query":"replay query"}`, history)
	searchFavorites := searcher.mine(`SELECT title FROM search_favorites WHERE user_id = $1 ORDER BY title`)
	searchHistory := searcher.mine(`SELECT query FROM search_history WHERE user_id = $1 ORDER BY query`)
	replays["POST /v1/search/events"] = searcher.replay("/v1/search/events", `{"type":"search_failed","event_id":"`+ids.Real().String()+`","payload":{}}`, searcher.mine(`SELECT count(*)::text FROM search_events WHERE user_id = $1`))
	replays["DELETE /v1/search/favorites"] = searcher.replay("/v1/search/favorites", `{"kind":"artist","title":"Delete Me"}`, searchFavorites)
	replays["PUT /v1/search/favorites"] = searcher.replay("/v1/search/favorites", `{"kind":"artist","title":"Add Me"}`, searchFavorites)
	replays["DELETE /v1/search/history"] = searcher.replay("/v1/search/history", ``, searchHistory)
	replays["POST /v1/search/history"] = searcher.replay("/v1/search/history", `{"query":"replay query"}`, searchHistory)
	replays["DELETE /v1/playback/queue-state"] = eraser.replay("/v1/playback/queue-state", ``, eraser.mine(`SELECT track_ids::text || ':' || (erased_at IS NULL)::text FROM playback_queue_state WHERE user_id = $1`))
	add(http.MethodPut, "/v1/playback/queue-state", "/v1/playback/queue-state", `{"track_ids":`+ids3(c, d)+`,"natural_order":`+ids3(c, d)+`,"current_index":1,"position_ms":10,"repeat_mode":"off","shuffled":false}`, queue)
	add(http.MethodPut, "/v1/playback/queue-state/position", "/v1/playback/queue-state/position", `{"current_index":1,"current_track_id":"`+d+`","position_ms":20}`, queue)
	add(http.MethodPost, "/v1/playlists", "/v1/playlists", `{"name":"Keyed"}`, playlists)
	add(http.MethodDelete, "/v1/playlists/{playlistId}", "/v1/playlists/"+deletePlaylist, ``, playlists)
	add(http.MethodPatch, "/v1/playlists/{playlistId}", "/v1/playlists/"+renamePlaylist, `{"name":"Renamed"}`, playlists)
	add(http.MethodDelete, "/v1/playlists/{playlistId}/tracks", tracksPath, `{"track_ids":`+ids3(a)+`}`, playlistRows(tracksPlaylist))
	add(http.MethodPost, "/v1/playlists/{playlistId}/tracks", tracksPath, `{"track_id":"`+d+`"}`, playlistRows(tracksPlaylist))
	add(http.MethodPost, "/v1/playlists/{playlistId}/tracks/batch", tracksPath+"/batch", `{"track_ids":`+ids3(e)+`}`, playlistRows(tracksPlaylist))
	add(http.MethodPatch, "/v1/playlists/{playlistId}/tracks/reorder", tracksPath+"/reorder", `{"track_ids":`+ids3(e, d, c, b)+`}`, playlistRows(tracksPlaylist))
	replays["POST /v1/public/telemetry/events"] = open
	add(http.MethodPost, "/v1/tracks", "/v1/tracks", `{"title":"Created Once","artist":"Replay Artist"}`, catalogAndJobs)
	add(http.MethodPost, "/v1/tracks/featured-backfill", "/v1/tracks/featured-backfill?limit=10&offset=0", ``, catalogAndJobs)
	add(http.MethodDelete, "/v1/tracks/{trackId}", "/v1/tracks/"+deleteTrack, ``, catalogAndJobs)
	add(http.MethodPost, "/v1/tracks/{trackId}/audio/recover", "/v1/tracks/"+recoverTrack+"/audio/recover", ``, catalogAndJobs)
	add(http.MethodPost, "/v1/tracks/{trackId}/reacquire", "/v1/tracks/"+reacquireTrack+"/reacquire", ``, catalogAndJobs)
	add(http.MethodPost, "/v1/tracks/{trackId}/retry", "/v1/tracks/"+retryTrack+"/retry", ``, catalogAndJobs)
	add(http.MethodPatch, "/v1/tracks/{trackId}/track-number", "/v1/tracks/"+numberTrack+"/track-number", `{"track_number":3}`, catalogAndJobs)

	declared := map[string]string{}
	for _, op := range apispectest.Operations(t, spec) {
		declared[op.Method+" "+op.Path] = op.Write
	}
	for id, replay := range replays {
		method, _, _ := strings.Cut(id, " ")
		w.watched[method+" "+replay.Target] = replay.State
	}

	apispectest.ReplaysWrites(t, w, spec, replays)

	for id, replay := range replays {
		method, _, _ := strings.Cut(id, " ")
		key := method + " " + replay.Target
		first := w.seen[key]
		if len(first) < 2 || first[0] >= http.StatusMultipleChoices {
			t.Errorf("%s: the replay answered %v, so the first call did not succeed and the repeat proved nothing", id, first)
		}
		if declared[id] != "no-effect" && !w.moved[key] {
			t.Errorf("%s: the first call changed no state, so comparing the repeat against it proved nothing", id)
		}
	}
}

func collectRefs(node any, refs map[string]bool) {
	switch v := node.(type) {
	case map[string]any:
		for key, child := range v {
			if ref, ok := child.(string); ok && key == "$ref" {
				refs[ref] = true
				continue
			}
			collectRefs(child, refs)
		}
	case []any:
		for _, child := range v {
			collectRefs(child, refs)
		}
	}
}

func TestWire_EveryRefInTheSpecNamesASchemaTheSpecHolds(t *testing.T) {
	t.Parallel()
	var doc struct {
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}
	raw := buildProductionSpec(t, acquisitionRouter(t))
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	var whole any
	if err := json.Unmarshal(raw, &whole); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	refs := map[string]bool{}
	collectRefs(whole, refs)
	for ref := range refs {
		name, found := strings.CutPrefix(ref, "#/components/schemas/")
		if _, held := doc.Components.Schemas[name]; !found || !held {
			t.Errorf("the spec refers to %q, which it does not hold", ref)
		}
	}
}

var closedSetName = regexp.MustCompile(`(^|_)(kind|status|type|stage|state|confidence|provider|reason|role|level|mode|source|code|tier|relationship|quality|sort)$`)

func isUnclosedString(schema map[string]any) bool {
	if _, closed := schema["enum"]; closed {
		return false
	}
	if _, closed := schema["const"]; closed {
		return false
	}
	if _, formatted := schema["format"]; formatted {
		return false
	}
	switch kind := schema["type"].(type) {
	case string:
		return kind == "string"
	case []any:
		return slices.Contains(kind, any("string"))
	}
	return false
}

type specResponseDocument struct {
	Components struct {
		Schemas map[string]json.RawMessage `json:"schemas"`
	} `json:"components"`
	Paths map[string]map[string]struct {
		Responses map[string]struct {
			Content map[string]struct {
				Schema json.RawMessage `json:"schema"`
			} `json:"content"`
		} `json:"responses"`
	} `json:"paths"`
}

func refsOf(t *testing.T, raw json.RawMessage) map[string]bool {
	t.Helper()
	var node any
	if err := json.Unmarshal(raw, &node); err != nil {
		t.Fatalf("decode a schema: %v", err)
	}
	refs := map[string]bool{}
	collectRefs(node, refs)
	return refs
}

func responseRoots(doc specResponseDocument) []json.RawMessage {
	var roots []json.RawMessage
	for _, operations := range doc.Paths {
		for _, op := range operations {
			for _, response := range op.Responses {
				for _, media := range response.Content {
					roots = append(roots, media.Schema)
				}
			}
		}
	}
	return roots
}

func responseSchemaNames(t *testing.T, doc specResponseDocument) map[string]bool {
	t.Helper()
	reached := map[string]bool{}
	var queue []string
	visit := func(raw json.RawMessage) {
		for ref := range refsOf(t, raw) {
			name, found := strings.CutPrefix(ref, "#/components/schemas/")
			if found && !reached[name] {
				reached[name] = true
				queue = append(queue, name)
			}
		}
	}
	for _, root := range responseRoots(doc) {
		visit(root)
	}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		visit(doc.Components.Schemas[name])
	}
	return reached
}

func closedSetCandidates(t *testing.T, spec []byte) map[string]bool {
	t.Helper()
	var doc specResponseDocument
	if err := json.Unmarshal(spec, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	found := map[string]bool{}
	for name := range responseSchemaNames(t, doc) {
		var schema struct {
			Properties map[string]map[string]any `json:"properties"`
		}
		if err := json.Unmarshal(doc.Components.Schemas[name], &schema); err != nil {
			t.Fatalf("decode schema %s: %v", name, err)
		}
		for field, property := range schema.Properties {
			if closedSetName.MatchString(strings.ToLower(field)) {
				found[name+"."+field] = isUnclosedString(property)
			}
		}
	}
	return found
}

func reportClosedSetFindings(t *testing.T, candidates map[string]bool) {
	t.Helper()
	for name, unclosed := range candidates {
		if unclosed {
			t.Errorf("%s is a response string named like a closed set but the spec gives it neither an enum nor a format: give it a Go string type with constants, or mark open text with a format tag (format:\"text\", or format:\"opaque\" for a token)", name)
		}
	}
}

func TestWire_EveryClosedSetFieldTheSpecHoldsIsAnEnumOrNamedFreeText(t *testing.T) {
	t.Parallel()
	candidates := closedSetCandidates(t, buildProductionSpec(t, acquisitionRouter(t)))
	if len(candidates) == 0 {
		t.Fatal("no field named like a closed set, so this test checked nothing")
	}
	reportClosedSetFindings(t, candidates)
}

func TestClosedSetCandidates_FlagsAPlainStringNamedLikeAClosedSetAndNotATypedOne(t *testing.T) {
	spec := []byte(`{
		"components": {"schemas": {
			"Thing": {"properties": {
				"kind": {"type": "string"},
				"status": {"type": "string", "enum": ["a"]},
				"stage": {"const": "x", "type": "string"},
				"note_type": {"type": "string", "format": "text"},
				"created_at": {"type": "string", "format": "date-time"},
				"title": {"type": "string"},
				"part": {"$ref": "#/components/schemas/Part"}
			}},
			"Part": {"properties": {"mode": {"type": "string"}}},
			"Ask": {"properties": {"kind": {"type": "string"}}}
		}},
		"paths": {"/v1/things": {"post": {
			"parameters": [{"name": "sort", "in": "query", "schema": {"type": "string"}}],
			"requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Ask"}}}},
			"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}}}
		}}}
	}`)

	got := closedSetCandidates(t, spec)

	want := map[string]bool{
		"Thing.kind":      true,
		"Thing.status":    false,
		"Thing.stage":     false,
		"Thing.note_type": false,
		"Part.mode":       true,
	}
	if !maps.Equal(got, want) {
		t.Errorf("candidates = %v, want %v", got, want)
	}
}

type schemaNode struct {
	Ref                  string                `json:"$ref"`
	Type                 json.RawMessage       `json:"type"`
	Properties           map[string]schemaNode `json:"properties"`
	AdditionalProperties json.RawMessage       `json:"additionalProperties"`
	Items                *schemaNode           `json:"items"`
}

func (n schemaNode) allows(kind string) bool {
	var one string
	if json.Unmarshal(n.Type, &one) == nil {
		return one == kind
	}
	var many []string
	return json.Unmarshal(n.Type, &many) == nil && slices.Contains(many, kind)
}

type servedAgainstSchema struct {
	schemas map[string]schemaNode
	gaps    []string
}

func (c *servedAgainstSchema) check(path string, node schemaNode, served json.RawMessage) {
	if name, found := strings.CutPrefix(node.Ref, "#/components/schemas/"); found {
		node = c.schemas[name]
	}
	var kind string
	switch first := strings.TrimSpace(string(served)); {
	case strings.HasPrefix(first, "{"):
		kind = "object"
		c.checkObject(path, node, served)
	case strings.HasPrefix(first, "["):
		kind = "array"
		var items []json.RawMessage
		_ = json.Unmarshal(served, &items)
		for i, item := range items {
			if node.Items == nil {
				c.gaps = append(c.gaps, path+" has no items schema")
				break
			}
			c.check(fmt.Sprintf("%s[%d]", path, i), *node.Items, item)
		}
	case strings.HasPrefix(first, `"`):
		kind = "string"
	case first == "null":
		return
	case first == "true" || first == "false":
		kind = "boolean"
	case strings.ContainsAny(first, ".eE"):
		kind = "number"
	default:
		kind = "integer"
	}
	if !node.allows(kind) && (kind != "integer" || !node.allows("number")) {
		c.gaps = append(c.gaps, fmt.Sprintf("%s is served as %s, typed %s", path, kind, node.Type))
	}
}

func (c *servedAgainstSchema) checkObject(path string, node schemaNode, served json.RawMessage) {
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(served, &fields)
	var rest *schemaNode
	if len(node.AdditionalProperties) > 0 && string(node.AdditionalProperties) != "true" && string(node.AdditionalProperties) != "false" {
		rest = &schemaNode{}
		_ = json.Unmarshal(node.AdditionalProperties, rest)
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		switch prop, named := node.Properties[key]; {
		case named:
			c.check(path+"."+key, prop, fields[key])
		case rest != nil:
			c.check(path+"."+key, *rest, fields[key])
		default:
			c.gaps = append(c.gaps, path+"."+key+" is served but not in the schema")
		}
	}
}

func TestWire_TheLiveMetricsSchemaDescribesTheRequestMetricsObjectItServes(t *testing.T) {
	var served map[string]json.RawMessage
	decodeLive(t, servedLive(t, liveSources(t)), &served)
	if served["requestmetrics"] == nil {
		t.Fatalf("GET /metrics/live serves no requestmetrics object, want the store health the bridge maps")
	}
	raw, err := os.ReadFile(openAPISpecPath)
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]schemaNode `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	only := map[string]json.RawMessage{"requestmetrics": served["requestmetrics"]}
	wrapped, err := json.Marshal(only)
	if err != nil {
		t.Fatalf("encode the requestmetrics object: %v", err)
	}

	c := &servedAgainstSchema{schemas: doc.Components.Schemas}
	c.check("LiveMetricsResponse", schemaNode{Ref: "#/components/schemas/LiveMetricsResponse"}, wrapped)

	if len(c.gaps) > 0 {
		t.Errorf("the schema of /observe/metrics/live does not describe what it serves under requestmetrics: %q", c.gaps)
	}
}

func TestWire_OpenAPISpecFailsWhenAV1RouteSkipsTheHelpers(t *testing.T) {
	r := acquisitionRouter(t)
	r.Get("/v1/unregistered", func(http.ResponseWriter, *http.Request) {})

	_, err := apispec.Build(r)

	if err == nil || !strings.Contains(err.Error(), "GET /v1/unregistered") {
		t.Fatalf("Build error = %v, want it to name GET /v1/unregistered", err)
	}
}
