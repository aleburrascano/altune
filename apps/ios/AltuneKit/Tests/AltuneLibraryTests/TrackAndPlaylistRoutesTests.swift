import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct TrackAndPlaylistRoutesTests {
    let rig = Rig()

    private func servers(_ transport: StubTransport) -> LibraryServers {
        LiveLibrary.servers(
            serverURL: URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/"),
            transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test(
        "re-acquiring a track posts to its own path, and the track number is a PATCH with the number"
    )
    func trackWrites() async throws {
        let reacquired = StubTransport(status: 202, json: "")
        try await servers(reacquired).library.reacquire(trackID: "t 1")
        #expect(reacquired.requests.first?.method == "POST")
        #expect(reacquired.requests.first?.path == "/v1/tracks/t%201/reacquire")

        let numbered = StubTransport(status: 204, json: "")
        try await servers(numbered).library.setTrackNumber(id: "t1", to: 7)
        #expect(numbered.requests.first?.method == "PATCH")
        #expect(numbered.requests.first?.path == "/v1/tracks/t1/track-number")
        #expect(numbered.requests.first?.body == "{\"track_number\":7}")
    }

    @Test("[playlists.track.add] [playlists.track.remove] one song: added alone, removed in batch")
    func singleRoutes() async throws {
        let transport = StubTransport { sent in
            sent.method == "DELETE" ? .json(200, "{\"removed\":1}") : .json(204, "")
        }
        let playlists = servers(transport).playlists

        let outcome = try await playlists.addTracks(["a"], to: "p1")
        let removed = try await playlists.removeTracks(["a"], from: "p1")

        #expect(outcome == AddOutcome(added: 1, skipped: 0))
        #expect(removed == 1)
        let sent = transport.requests.map { "\($0.method) \($0.path) \($0.body)" }
        #expect(
            sent == [
                "POST /v1/playlists/p1/tracks {\"track_id\":\"a\"}",
                "DELETE /v1/playlists/p1/tracks {\"track_ids\":[\"a\"]}",
            ])
    }

    @Test(
        "a song that is already in the playlist counts as skipped, any other refusal is a failure")
    func alreadyThere() async throws {
        let conflict = StubTransport(status: 409, json: "{}")
        let outcome = try await servers(conflict).playlists.addTracks(["a"], to: "p1")
        #expect(outcome == AddOutcome(added: 0, skipped: 1))

        let full = StubTransport(status: 400, json: "{}")
        do {
            _ = try await servers(full).playlists.addTracks(["a"], to: "p1")
            Issue.record("expected a failure")
        } catch {
            #expect(error == .refused(.rejected))
        }
    }

    @Test("a reorder sends the whole order to the reorder path")
    func reorderRequest() async throws {
        let transport = StubTransport(status: 204, json: "")
        try await servers(transport).playlists.reorder(["b", "a"], in: "p1")
        let sent = try #require(transport.requests.first)
        #expect(sent.method == "PATCH")
        #expect(sent.path == "/v1/playlists/p1/tracks/reorder")
        #expect(sent.body == "{\"track_ids\":[\"b\",\"a\"]}")
    }

    @Test(
        "[playlists.track.reorder] moving a song down sends the swapped order and then reads the playlist again"
    )
    func moveDown() async {
        await rig.playlists.onDetail { _ in
            .success(
                PlaylistDetail(
                    playlist: Fixture.playlist("p"), totalDurationSeconds: 60,
                    tracks: [Fixture.track("a"), Fixture.track("b"), Fixture.track("c")]))
        }
        let model = rig.feature.makePlaylistDetail(
            id: "p", playlists: rig.feature.makePlaylistsModel())
        await model.load()

        #expect(!model.canMove(Fixture.track("a"), by: -1))
        #expect(model.canMove(Fixture.track("a"), by: 1))
        let outcome = await model.move(Fixture.track("a"), by: 1)

        guard case .done = outcome else {
            Issue.record("expected done, got \(outcome)")
            return
        }
        #expect(await rig.playlists.log.calls.contains(.reorder(["b", "a", "c"], "p")))
    }

    @Test("a reorder the server refuses says what happened and keeps the order")
    func moveRefused() async {
        await rig.playlists.onDetail { _ in
            .success(
                PlaylistDetail(
                    playlist: Fixture.playlist("p"), totalDurationSeconds: 60,
                    tracks: [Fixture.track("a"), Fixture.track("b")]))
        }
        await rig.playlists.onReorder { _, _ in .failure(.offline) }
        let model = rig.feature.makePlaylistDetail(
            id: "p", playlists: rig.feature.makePlaylistsModel())
        await model.load()

        let outcome = await model.move(Fixture.track("b"), by: -1)

        guard case .rejected(let message) = outcome else {
            Issue.record("expected rejected, got \(outcome)")
            return
        }
        #expect(message == "Couldn't reorder Mix. You seem to be offline. Try again.")
        #expect(model.tracks.map(\.id) == ["a", "b"])
    }

    @Test("re-acquiring asks the server once, lets the list look again and words a refusal")
    func reacquire() async {
        let actions = rig.feature.makeTrackActions()
        let reloaded = Recorder()
        actions.onRetried = { reloaded.set([$0]) }

        await actions.reacquire(Fixture.track("a"))
        #expect(await rig.library.log.calls == [.reacquire("a")])
        #expect(reloaded.value == ["a"])

        await rig.library.onReacquire { _ in .failure(.refused(.conflict)) }
        await actions.reacquire(Fixture.track("b"))
        #expect(
            actions.failure
                == "Couldn't re-acquire Song b. That is not allowed right now. Try again.")
    }

    @Test(
        "[library-browse.track-number.set] a track number is sent once and a refusal keeps what the person typed"
    )
    func trackNumber() async {
        let actions = rig.feature.makeTrackActions()

        #expect(await actions.setTrackNumber(Fixture.track("a"), to: 3))
        #expect(await rig.library.log.calls == [.trackNumber("a", 3)])

        await rig.library.onTrackNumber { _, _ in .failure(.timedOut) }
        #expect(await actions.setTrackNumber(Fixture.track("b"), to: 4) == false)
        #expect(
            actions.failure
                == "Couldn't set the track number of Song b. The server took too long to answer. Try again."
        )
    }
}
