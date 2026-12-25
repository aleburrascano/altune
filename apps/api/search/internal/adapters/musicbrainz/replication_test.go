package musicbrainz_test

import (
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/core/catalog"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	replicationToken  = "feed-key-for-tests-only"
	replicationPacket = catalog.Sequence(191283)
	packetPath        = "/api/musicbrainz/replication-191283-v2.tar.bz2"
)

type packetRoute struct {
	status int
	body   []byte
	hangUp bool
}

type packetServer struct {
	mu      sync.Mutex
	queries []string
}

func hangUp(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		t.Error("the test server cannot hang up")
		return
	}
	conn, _, err := hijacker.Hijack()
	if err != nil {
		t.Errorf("hijack: %v", err)
		return
	}
	_ = conn.Close()
}

func replicationAt(t *testing.T, routes map[string]packetRoute) (*musicbrainz.Replication, *packetServer) {
	t.Helper()
	served := &packetServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served.mu.Lock()
		served.queries = append(served.queries, r.URL.Path+"?"+r.URL.RawQuery)
		served.mu.Unlock()
		route, ok := routes[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if route.hangUp {
			hangUp(t, w)
			return
		}
		if route.status != 0 {
			w.WriteHeader(route.status)
		}
		_, _ = w.Write(route.body)
	}))
	t.Cleanup(srv.Close)
	feed, err := musicbrainz.NewReplication(srv.Client(), srv.URL+"/api/musicbrainz/", replicationToken)
	if err != nil {
		t.Fatalf("NewReplication: %v", err)
	}
	return feed, served
}

func TestNewReplication_RefusesAMissingClientBaseOrToken(t *testing.T) {
	_, noClient := musicbrainz.NewReplication(nil, musicbrainz.ReplicationBase, replicationToken)
	_, noBase := musicbrainz.NewReplication(&http.Client{}, "", replicationToken)
	_, noToken := musicbrainz.NewReplication(&http.Client{}, musicbrainz.ReplicationBase, " ")

	if !errors.Is(noClient, musicbrainz.ErrReplicationClientRequired) || !errors.Is(noBase, musicbrainz.ErrReplicationBaseRequired) || !errors.Is(noToken, musicbrainz.ErrReplicationTokenRequired) {
		t.Errorf("errors = %v, %v, %v; want a client, a base and a token required", noClient, noBase, noToken)
	}
}

func TestReplication_AsksForThePacketByItsNumberWithTheToken(t *testing.T) {
	feed, served := replicationAt(t, map[string]packetRoute{packetPath: {body: archive(t, "packet_191283")}})

	if _, err := feed.Packet(t.Context(), replicationPacket); err != nil {
		t.Fatalf("Packet: %v", err)
	}

	if len(served.queries) != 1 || served.queries[0] != packetPath+"?token="+replicationToken {
		t.Errorf("requests = %d, want one ask for packet 191283 with the token", len(served.queries))
	}
}

func TestReplication_ReadsEachChangeInOrderWithItsTableOpTransactionAndRows(t *testing.T) {
	feed, _ := replicationAt(t, map[string]packetRoute{packetPath: {body: archive(t, "packet_191283")}})

	packet, err := feed.Packet(t.Context(), replicationPacket)
	if err != nil {
		t.Fatalf("Packet: %v", err)
	}

	want := catalog.Origin{Schema: 31, Replication: replicationPacket, SourceAt: time.Date(2026, 12, 16, 1, 0, 3, 500000000, time.UTC)}
	if packet.Origin.Schema != want.Schema || packet.Origin.Replication != want.Replication || !packet.Origin.SourceAt.Equal(want.SourceAt) {
		t.Errorf("origin = %+v, want %+v", packet.Origin, want)
	}
	c := packet.Changes
	if len(c) != 5 {
		t.Fatalf("changes = %+v, want 5", c)
	}
	inserted := c[0]
	if inserted.Seq != 1 || inserted.Transaction != 900 || inserted.Table != "artist" || inserted.Op != catalog.OpInsert || inserted.Old != nil ||
		inserted.New["id"] != catalog.Text("9") || inserted.New["gid"] != catalog.Text("e1f2a3b4-c5d6-4e7f-8a9b-0c1d2e3f4a5b") ||
		inserted.New["name"] != catalog.Text("new one") || inserted.New["area"] != catalog.Null || inserted.New["ended"] != catalog.Text("f") {
		t.Errorf("change 1 = %+v, want the insert of artist 9 with no area in transaction 900", inserted)
	}
	updated := c[1]
	if updated.Op != catalog.OpUpdate || updated.Old["id"] != catalog.Text("7") || updated.Old["area"] != catalog.Text("222") || len(updated.New) != 1 || updated.New["name"] != catalog.Text("Sombr") {
		t.Errorf("change 2 = %+v, want the update of artist 7 renamed Sombr", updated)
	}
	if deleted := c[2]; deleted.Op != catalog.OpDelete || deleted.Table != "url" || deleted.Transaction != 901 || deleted.New != nil || deleted.Old["id"] != catalog.Text("55") {
		t.Errorf("change 3 = %+v, want the delete of url 55", deleted)
	}
	if other := c[3]; other.Table != "cover_art_archive.art_type" {
		t.Errorf("change 4 table = %q, want a table of another schema named with its schema", other.Table)
	}
	if credit := c[4]; credit.Seq != 5 || credit.Table != "artist_credit_name" || credit.New["name"] != catalog.Text(`the "kid"`) || credit.New["position"] != catalog.Text("1") {
		t.Errorf("change 5 = %+v, want credit 3 position 1 named the \"kid\"", credit)
	}
}

func TestReplication_APacketNotPublishedYetIsNotYet(t *testing.T) {
	feed, _ := replicationAt(t, nil)

	_, err := feed.Packet(t.Context(), replicationPacket)

	if !errors.Is(err, catalog.ErrPacketNotYet) {
		t.Errorf("err = %v, want the packet not published yet", err)
	}
}

func TestReplication_ARefusedTokenStopsTheFeed(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		feed, _ := replicationAt(t, map[string]packetRoute{packetPath: {status: status}})

		_, err := feed.Packet(t.Context(), replicationPacket)

		if !errors.Is(err, catalog.ErrFeedRefused) {
			t.Errorf("status %d: err = %v, want the token refused", status, err)
		}
	}
}

func TestReplication_EveryErrorNamesTheAddressWithTheTokenMasked(t *testing.T) {
	for name, route := range map[string]*packetRoute{
		"not yet":        nil,
		"refused":        {status: http.StatusForbidden},
		"server error":   {status: http.StatusInternalServerError},
		"unparseable":    {body: archive(t, "packet_bad_json")},
		"not an archive": {body: []byte("not bzip2")},
		"hung up":        {hangUp: true},
	} {
		t.Run(name, func(t *testing.T) {
			routes := map[string]packetRoute{}
			if route != nil {
				routes[packetPath] = *route
			}
			feed, _ := replicationAt(t, routes)

			_, err := feed.Packet(t.Context(), replicationPacket)

			if err == nil || strings.Contains(err.Error(), replicationToken) || !strings.Contains(err.Error(), "replication-191283-v2.tar.bz2?token=***") {
				t.Errorf("err = %q, want the packet's address with token=*** and never the token", err)
			}
		})
	}
}

func TestReplication_ATransportErrorMasksTheTokenAsGivenAndAsTheAddressEscapesIt(t *testing.T) {
	const token = "feed+key/for=tests"
	srv := httptest.NewServer(http.NotFoundHandler())
	base := srv.URL + "/api/musicbrainz/"
	srv.Close()
	feed, err := musicbrainz.NewReplication(&http.Client{Timeout: time.Second}, base, token)
	if err != nil {
		t.Fatalf("NewReplication: %v", err)
	}

	_, err = feed.Packet(t.Context(), replicationPacket)

	if err == nil || strings.Contains(err.Error(), token) || strings.Contains(err.Error(), url.QueryEscape(token)) || !strings.Contains(err.Error(), "replication-191283-v2.tar.bz2?token=***") {
		t.Errorf("err = %q, want the address with token=*** and the token in neither its given nor its escaped form", err)
	}
}

func TestReplication_AServerErrorIsAnErrorThatIsNeitherNotYetNorRefused(t *testing.T) {
	feed, _ := replicationAt(t, map[string]packetRoute{packetPath: {status: http.StatusInternalServerError}})

	_, err := feed.Packet(t.Context(), replicationPacket)

	if err == nil || errors.Is(err, catalog.ErrPacketNotYet) || errors.Is(err, catalog.ErrFeedRefused) || !strings.Contains(err.Error(), "500") {
		t.Errorf("err = %v, want a plain error naming the 500", err)
	}
}

func TestReplication_APacketThatDoesNotParseIsAnError(t *testing.T) {
	for _, fixture := range []string{"packet_bad_json", "packet_wrong_sequence", "packet_other_keys"} {
		t.Run(fixture, func(t *testing.T) {
			feed, _ := replicationAt(t, map[string]packetRoute{packetPath: {body: archive(t, fixture)}})

			packet, err := feed.Packet(t.Context(), replicationPacket)

			if err == nil || errors.Is(err, catalog.ErrPacketNotYet) || errors.Is(err, catalog.ErrFeedRefused) || len(packet.Changes) != 0 {
				t.Errorf("Packet = %d changes, %v; want no changes and a plain error", len(packet.Changes), err)
			}
		})
	}
}

func TestReplication_AKeptTableWhoseKeyColumnsAreNotTheMirrorsIsAnErrorNamingIt(t *testing.T) {
	feed, _ := replicationAt(t, map[string]packetRoute{packetPath: {body: archive(t, "packet_other_keys")}})

	_, err := feed.Packet(t.Context(), replicationPacket)

	if err == nil || !strings.Contains(err.Error(), "artist") || !strings.Contains(err.Error(), "gid") {
		t.Errorf("err = %v, want an error naming the artist table's keys gid", err)
	}
}
