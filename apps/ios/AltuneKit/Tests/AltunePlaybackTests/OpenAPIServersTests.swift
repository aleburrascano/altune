import AltunePlayback
import AltunePlaybackTesting
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OpenAPIServersTests {
    private func servers(_ transport: StubTransport) throws -> PlaybackServers {
        LivePlayback.servers(
            serverURL: try #require(URL(string: "https://api.altune.test")),
            transport: transport,
            tokens: FixedTokens(token: "tok"),
            playStarts: RecordingPlayStartSink())
    }

    private static func audioReply(url: String = "https://cdn.altune.test/a.m4a") -> String {
        """
        {"urls":[{"track_id":"a","url":"\(url)","version":"1","expires_at":"2027-01-15T08:00:00.5Z"}],
         "prefetch_enabled":false}
        """
    }

    // MARK: Audio urls

    @Test("audio urls are asked for by id, with the bearer token, and read with their expiry")
    func audioURLs() async throws {
        let transport = StubTransport(json: Self.audioReply())
        let batch = try await servers(transport).urls.resolve(["a"])

        #expect(batch.urls.first?.url.absoluteString == "https://cdn.altune.test/a.m4a")
        #expect(batch.urls.first?.expiresAt == Date(timeIntervalSince1970: 1_800_000_000.5))
        #expect(!batch.prefetchEnabled)
        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/audio-urls")
        #expect(sent.body == #"{"track_ids":["a"]}"#)
        #expect(sent.authorization == "Bearer tok")
    }

    @Test("a link that is not https is an unreadable reply, never handed to the engine")
    func plainHTTP() async throws {
        let transport = StubTransport(json: Self.audioReply(url: "http://cdn.altune.test/a.m4a"))
        await #expect(throws: RequestFailure.unreadableReply) {
            try await servers(transport).urls.resolve(["a"])
        }
    }

    @Test("an expiry that is not a time is an unreadable reply")
    func badExpiry() async throws {
        let json = """
            {"urls":[{"track_id":"a","url":"https://cdn.altune.test/a","version":"1","expires_at":"soon"}],
             "prefetch_enabled":true}
            """
        await #expect(throws: RequestFailure.unreadableReply) {
            try await servers(StubTransport(json: json)).urls.resolve(["a"])
        }
    }

    @Test("a connection that is down is offline")
    func offline() async throws {
        let transport = StubTransport { _ in .failure(URLError(.notConnectedToInternet)) }
        await #expect(throws: RequestFailure.offline) {
            try await servers(transport).urls.resolve(["a"])
        }
    }

    @Test("a recovery request goes to the track's own path")
    func recover() async throws {
        let transport = StubTransport(status: 202, json: "")
        try await servers(transport).recovery.recover(trackID: "a b")
        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/tracks/a%20b/audio/recover")
    }

    // MARK: Queue state

    private static let queueReply = """
        {"track_ids":["a","b"],"natural_order":["a","b"],"current_index":1,"position_ms":4000,
         "shuffled":true,"repeat_mode":"all","source_id":"","source":null,
         "current_track":{"id":"b","title":"Song b","artist":"Artist","artwork_url":"https://img.altune.test/b.jpg",
          "duration_seconds":200.5,"acquisition_status":"ready"}}
        """

    @Test("the saved queue is read with its current track")
    func loadQueue() async throws {
        let queue = try await servers(StubTransport(json: Self.queueReply)).queueState.load()
        #expect(queue?.trackIDs == ["a", "b"])
        #expect(queue?.currentIndex == 1)
        #expect(queue?.positionMs == 4_000)
        #expect(queue?.shuffled == true)
        #expect(queue?.repeatMode == .all)
        #expect(queue?.currentTrack?.trackID == "b")
        #expect(queue?.currentTrack?.artworkURL?.absoluteString == "https://img.altune.test/b.jpg")
    }

    @Test("a current track that is not ready is left out, and an empty queue is nothing saved")
    func loadQueueEdges() async throws {
        let pending = Self.queueReply.replacingOccurrences(of: #""ready""#, with: #""pending""#)
        let queue = try await servers(StubTransport(json: pending)).queueState.load()
        #expect(queue?.currentTrack == nil)

        let empty = """
            {"track_ids":[],"natural_order":[],"current_index":0,"position_ms":0,"shuffled":false,
             "repeat_mode":"off","source_id":"","source":null}
            """
        #expect(try await servers(StubTransport(json: empty)).queueState.load() == nil)
    }

    @Test("a queue is saved as a PUT of its ids, order, index, position and modes")
    func saveQueue() async throws {
        let transport = StubTransport(status: 204, json: "")
        try await servers(transport).queueState.save(
            QueueToSave(
                trackIDs: ["a", "b"], naturalOrder: ["b", "a"], currentIndex: 0, positionMs: 9,
                shuffled: true, repeatMode: .one))
        let sent = try #require(transport.requests.first)
        #expect(sent.method == "PUT")
        #expect(sent.path == "/v1/playback/queue-state")
        #expect(sent.body.contains(#""track_ids":["a","b"]"#))
        #expect(sent.body.contains(#""natural_order":["b","a"]"#))
        #expect(sent.body.contains(#""repeat_mode":"one""#))
        #expect(sent.body.contains(#""position_ms":9"#))
        #expect(sent.body.contains(#""shuffled":true"#))
    }

    private static func page(_ ids: [String], hasMore: Bool, status: String = "ready") -> String {
        let items = ids.map {
            """
            {"id":"\($0)","title":"Song","artist":"A","identity_key":"k","album":"",
             "duration_seconds":100,"added_at":"2026-01-01T00:00:00Z","acquisition_status":"\(status)",
             "artwork_url":"javascript:alert(1)"}
            """
        }
        return """
            {"items":[\(items.joined(separator: ","))],"total":\(ids.count),"limit":2000,"offset":0,
             "has_more":\(hasMore)}
            """
    }

    @Test("the library is read page by page until the server has no more, keeping ready tracks")
    func libraryTracks() async throws {
        let transport = StubTransport { sent in
            sent.query["offset"] == "0"
                ? .json(200, Self.page(["a", "b"], hasMore: true))
                : .json(200, Self.page(["c"], hasMore: false))
        }
        let library = try await servers(transport).queueState.libraryTracks()
        #expect(library.tracks.map(\.key) == ["a", "b", "c"])
        #expect(!library.truncated)
        #expect(transport.requests.map(\.query["offset"]) == ["0", "2000"])
        #expect(transport.requests.first?.query["limit"] == "2000")
        #expect(library.tracks.first?.artworkURL == nil)
    }

    @Test("a library of more than five pages is cut and says so")
    func libraryTruncated() async throws {
        let transport = StubTransport(json: Self.page(["a"], hasMore: true))
        let library = try await servers(transport).queueState.libraryTracks()
        #expect(library.truncated)
        #expect(transport.requests.count == 5)
    }

    @Test("tracks that are not ready are left out of the library")
    func libraryReadyOnly() async throws {
        let transport = StubTransport(json: Self.page(["a"], hasMore: false, status: "pending"))
        #expect(try await servers(transport).queueState.libraryTracks().tracks.isEmpty)
    }

    // MARK: Lyrics

    private static let lyricsReply = """
        {"plain":"la la","synced_lines":[
          {"line":"la","milliseconds":1000,"timecode":"00:01.00","duration":2000},
          {"line":"","milliseconds":3000,"timecode":"00:03.00","duration":1000}],
         "writers":["W"],"copyright":"C","degraded":false}
        """

    @Test("lyrics are asked for as a track by title and artist, and read with their lines")
    func lyrics() async throws {
        let transport = StubTransport(json: Self.lyricsReply)
        let lyrics = try await servers(transport).lyrics.lyrics(
            for: LyricsRequest(title: "Song", artist: "Band"))

        #expect(lyrics.plain == "la la")
        #expect(lyrics.syncedLines.map(\.milliseconds) == [1_000, 3_000])
        #expect(lyrics.writers == ["W"])
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/lyrics")
        #expect(sent.query == ["kind": "track", "title": "Song", "subtitle": "Band"])
    }

    @Test("an empty artist leaves the subtitle out")
    func lyricsNoArtist() async throws {
        let transport = StubTransport(json: Self.lyricsReply)
        let request = LyricsRequest(title: "Song", artist: "")
        _ = try await servers(transport).lyrics.lyrics(for: request)
        #expect(transport.requests.first?.query == ["kind": "track", "title": "Song"])
    }
}
