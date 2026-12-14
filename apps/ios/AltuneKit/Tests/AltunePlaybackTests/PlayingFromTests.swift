import AltunePlaybackTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@testable import AltunePlayback

@Suite(.timeLimit(.minutes(1)))
struct PlayingFromRuleTests {
    @Test("a library queue says it plays from the library and has no playlist to open")
    func library() throws {
        let line = try #require(PlayingFrom(.library))
        #expect(line.label == "Playing from your library")
        #expect(line.playlistID == nil)
    }

    @Test("a named playlist says its name and carries the playlist id for the link")
    func namedPlaylist() throws {
        let line = try #require(PlayingFrom(.playlist(id: "p-1", name: "Road trip")))
        #expect(line.label == "Playing from Road trip")
        #expect(line.playlistID == "p-1")
    }

    @Test("a playlist with no name, or a blank one, says a playlist and still carries the id")
    func unnamedPlaylist() throws {
        for name in [nil, "", "  "] {
            let line = try #require(PlayingFrom(.playlist(id: "p-2", name: name)))
            #expect(line.label == "Playing from a playlist")
            #expect(line.playlistID == "p-2")
        }
    }

    @Test("a search source and no source show no line")
    func none() {
        #expect(PlayingFrom(.search(query: nil)) == nil)
        #expect(PlayingFrom(nil) == nil)
    }
}

@Suite(.timeLimit(.minutes(1)))
struct QueueSourceWireTests {
    private func load(_ source: String, unavailable: String = "") async throws -> SavedQueue? {
        let reply = """
            {"track_ids":["a"],"natural_order":["a"],"current_index":0,"position_ms":0,
             "shuffled":false,"repeat_mode":"off","source_id":"","source":\(source)\(unavailable)}
            """
        let servers = LivePlayback.servers(
            serverURL: try #require(URL(string: "https://api.altune.test")),
            transport: StubTransport(json: reply),
            tokens: FixedTokens(token: "tok"),
            playStarts: RecordingPlayStartSink())
        return try await servers.queueState.load()
    }

    @Test("a library source is read from the reply")
    func library() async throws {
        #expect(try await load(#"{"kind":"library"}"#)?.source == .library)
    }

    @Test("a playlist source keeps its id and name")
    func playlist() async throws {
        let queue = try await load(#"{"kind":"playlist","playlist_id":"p-1","name":"Road trip"}"#)
        #expect(queue?.source == .playlist(id: "p-1", name: "Road trip"))
    }

    @Test("a playlist source without a name keeps its id")
    func unnamed() async throws {
        let queue = try await load(#"{"kind":"playlist","playlist_id":"p-1"}"#)
        #expect(queue?.source == .playlist(id: "p-1", name: nil))
    }

    @Test("an absent source is no line")
    func absent() async throws {
        let reply = """
            {"track_ids":["a"],"natural_order":["a"],"current_index":0,"position_ms":0,
             "shuffled":false,"repeat_mode":"off"}
            """
        let servers = LivePlayback.servers(
            serverURL: try #require(URL(string: "https://api.altune.test")),
            transport: StubTransport(json: reply),
            tokens: FixedTokens(token: "tok"),
            playStarts: RecordingPlayStartSink())
        #expect(try await servers.queueState.load()?.source == nil)
    }

    private func saved(_ source: QueueSource?) async throws -> String {
        let transport = StubTransport(status: 204, json: "")
        let servers = LivePlayback.servers(
            serverURL: try #require(URL(string: "https://api.altune.test")),
            transport: transport,
            tokens: FixedTokens(token: "tok"),
            playStarts: RecordingPlayStartSink())
        try await servers.queueState.save(
            QueueToSave(
                trackIDs: ["a"], naturalOrder: ["a"], currentIndex: 0, positionMs: 0,
                shuffled: false, repeatMode: .off, source: source))
        return try #require(transport.requests.first).body
    }

    @Test("a saved playlist, library or search source is sent in the body")
    func sendsSource() async throws {
        let playlist = try await saved(.playlist(id: "p-1", name: "Road trip"))
        let library = try await saved(.library)
        let search = try await saved(.search(query: "x"))
        let named = #""source":{"kind":"playlist","name":"Road trip","playlist_id":"p-1"}"#
        #expect(playlist.contains(named))
        #expect(library.contains(#""source":{"kind":"library"}"#))
        #expect(search.contains(#""source":{"kind":"search","query":"x"}"#))
    }

    @Test("a queue with no source sends none")
    func sendsNoSource() async throws {
        #expect(try await saved(nil).contains("source") == false)
    }

    @Test("a null, search or unknown source is no line")
    func noSource() async throws {
        #expect(try await load("null")?.source == nil)
        #expect(try await load(#"{"kind":"search","query":"x"}"#)?.source == .search(query: "x"))
        #expect(try await load(#"{"kind":"album"}"#) != nil)
        #expect(try await load(#"{"kind":"album"}"#)?.source == nil)
    }

    @Test("the unavailable flag is read, and absent means the song can play")
    func unavailable() async throws {
        let flagged = try await load("null", unavailable: #","current_track_unavailable":true"#)
        #expect(flagged?.currentTrackUnavailable == true)
        #expect(try await load("null")?.currentTrackUnavailable == false)
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct PlayingFromSnapshotTests {
    private func restored(
        source: QueueSource?, unavailable: Bool = false
    ) async -> (PlayerController, Rig) {
        let rig = Rig()
        let saved = SavedQueue(
            trackIDs: ["a", "b"], naturalOrder: ["a", "b"], currentIndex: 0, positionMs: 0,
            shuffled: false, repeatMode: .off, currentTrack: Rig.track("a"), source: source,
            currentTrackUnavailable: unavailable)
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks {
            .success(LibraryTracks(tracks: ["a", "b"].map(Rig.track), truncated: false))
        }
        let player = rig.player()
        player.start()
        await eventually { player.snapshot.queue.count == 2 }
        return (player, rig)
    }

    @Test("a restored queue shows where it came from")
    func showsSource() async {
        let (player, _) = await restored(source: .playlist(id: "p-1", name: "Road trip"))
        #expect(player.snapshot.playingFrom == .playlist(id: "p-1", name: "Road trip"))
        #expect(player.snapshot.currentUnavailable == false)
    }

    @Test("a restored queue says when the saved current song cannot play")
    func showsUnavailable() async {
        let (player, _) = await restored(source: .library, unavailable: true)
        #expect(player.snapshot.playingFrom == .library)
        #expect(player.snapshot.currentUnavailable)
    }

    @Test("a search source shows no line")
    func searchShowsNothing() async {
        let (player, _) = await restored(source: .search(query: "x"))
        #expect(player.snapshot.playingFrom == nil)
    }

    @Test("loading a new queue clears the line and the unavailable note")
    func newQueueClears() async {
        let (player, _) = await restored(source: .library, unavailable: true)
        player.playTracks([Rig.track("z")], startIndex: 0)
        #expect(player.snapshot.playingFrom == nil)
        #expect(player.snapshot.currentUnavailable == false)
    }

    @Test("the line stays through shuffle, repeat, reorder and skips")
    func lineStays() async {
        let source = QueueSource.playlist(id: "p-1", name: "Road trip")
        let (player, _) = await restored(source: source)
        let line = PlayingFrom(source)
        player.toggleShuffle()
        #expect(player.snapshot.playingFrom == line)
        player.cycleRepeat()
        #expect(player.snapshot.playingFrom == line)
        player.moveEntry(from: 1, to: 0)
        #expect(player.snapshot.playingFrom == line)
        player.skipNext()
        #expect(player.snapshot.playingFrom == line)
        player.skipPrevious()
        #expect(player.snapshot.playingFrom == line)
    }

    @Test("the unavailable note goes when the current song changes")
    func unavailableClearsOnSkip() async {
        let (player, _) = await restored(source: .library, unavailable: true)
        #expect(player.snapshot.currentUnavailable)
        player.skipNext()
        #expect(player.snapshot.currentUnavailable == false)
        player.skipPrevious()
        #expect(player.snapshot.currentUnavailable == false)
    }

    @Test("the unavailable note goes when the song ends on its own")
    func unavailableClearsOnEnd() async {
        let (player, rig) = await restored(source: .library, unavailable: true)
        rig.engine.emit(.state(.ended))
        #expect(player.snapshot.current?.key == "b")
        #expect(player.snapshot.currentUnavailable == false)
    }

    @Test("the unavailable note goes once the restored song plays")
    func unavailableClearsOnPlay() async {
        let (player, rig) = await restored(source: .library, unavailable: true)
        player.resume()
        rig.engine.emit(.state(.playing))
        #expect(player.snapshot.currentUnavailable == false)
        rig.engine.emit(.state(.paused))
        #expect(player.snapshot.currentUnavailable == false)
    }

    @Test("a failure notice for the song hides the unavailable note")
    func failureHidesUnavailable() async {
        let (player, rig) = await restored(source: .library, unavailable: true)
        rig.engine.emit(.failed(.decode))
        #expect(player.snapshot.failure == .unplayable)
        #expect(player.snapshot.currentUnavailable == false)
    }
}

private func isSave(_ call: FakeQueueStateServer.Call) -> Bool {
    if case .save = call { return true }
    return false
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SavedSourceTests {
    private func saves(_ rig: Rig) async -> [QueueToSave] {
        await rig.queueState.log.calls.compactMap {
            if case .save(let queue) = $0 { return queue }
            return nil
        }
    }

    private func restoredPlayer(_ rig: Rig, source: QueueSource?) async -> PlayerController {
        let saved = SavedQueue(
            trackIDs: ["a", "b"], naturalOrder: ["a", "b"], currentIndex: 0, positionMs: 0,
            shuffled: false, repeatMode: .off, currentTrack: Rig.track("a"), source: source)
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks {
            .success(LibraryTracks(tracks: ["a", "b"].map(Rig.track), truncated: false))
        }
        let player = rig.player()
        player.start()
        await eventually { player.snapshot.queue.count == 2 }
        return player
    }

    @Test("every save of a restored queue carries its source, through repeat and shuffle")
    func savesCarrySource() async throws {
        let rig = Rig()
        let source = QueueSource.playlist(id: "p-1", name: "Road trip")
        let player = await restoredPlayer(rig, source: source)
        player.cycleRepeat()
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)
        player.toggleShuffle()
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(2, matching: isSave)
        #expect(await saves(rig).map(\.source) == [source, source])
    }

    @Test("a new queue is saved with no source")
    func newQueueSavesNone() async throws {
        let rig = Rig()
        let player = await restoredPlayer(rig, source: .library)
        player.playTracks([Rig.track("z")], startIndex: 0)
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)
        #expect(await saves(rig).map(\.source) == [nil])
    }
}
