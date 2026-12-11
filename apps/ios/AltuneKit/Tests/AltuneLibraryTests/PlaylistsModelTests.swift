import AltuneAuthTesting
import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct PlaylistsModelTests {
    let rig = Rig()

    private func model(keys: [String] = ["k1", "k2", "k3"]) -> PlaylistsModel {
        let source = KeySource(keys)
        return rig.makeFeature(newKey: { source.next() }).makePlaylistsModel()
    }

    @Test("a new playlist is sent with its name trimmed and an idempotency key")
    func createSendsKey() async {
        let playlists = model()

        let outcome = await playlists.create(name: "  Road  ")

        #expect(await rig.playlists.log.calls.first == .create("Road", "k1"))
        guard case .done(let created) = outcome else {
            Issue.record("not created")
            return
        }
        #expect(created.text == "Created Road.")
    }

    @Test("a change that did not happen has words for the person, and one that did has none")
    func failureText() {
        #expect(PlaylistOutcome<Int>.done(1).failureText == nil)
        #expect(PlaylistOutcome<Int>.rejected("No.").failureText == "No.")
        #expect(PlaylistOutcome<Int>.busy.failureText == PlaylistOutcome<Int>.busyText)
    }

    @Test("a name the rules refuse never reaches the server")
    func createRefused() async {
        let playlists = model()
        let outcome = await playlists.create(name: "   ")
        #expect(outcome == .rejected("Give the playlist a name."))
        #expect(await rig.playlists.log.calls.isEmpty)
    }

    @Test("a retry of the same name after a failure keeps its key, a new name gets a new one")
    func keyIsKept() async {
        await rig.playlists.onCreate { _, _ in .failure(.timedOut) }
        let playlists = model()

        let first = await playlists.create(name: "Road")
        _ = await playlists.create(name: "Road")
        _ = await playlists.create(name: "Gym")

        #expect(
            first
                == .rejected(
                    "Couldn't create Road. The server took too long to answer. Try again."))
        let creates = await rig.playlists.log.calls
        #expect(creates == [.create("Road", "k1"), .create("Road", "k1"), .create("Gym", "k2")])
    }

    @Test("after a create succeeds the next one with the same name gets a fresh key")
    func keyIsRetiredOnSuccess() async {
        let playlists = model()
        _ = await playlists.create(name: "Road")
        _ = await playlists.create(name: "Road")
        #expect(
            await rig.playlists.log.calls.filter {
                if case .create = $0 { return true }
                return false
            } == [.create("Road", "k1"), .create("Road", "k2")])
    }

    @Test("creating from a selection adds the tracks in one batch and says what happened")
    func createWithTracks() async {
        await rig.playlists.onAdd { _, _ in .success(AddOutcome(added: 2, skipped: 1)) }
        let playlists = model()

        let outcome = await playlists.create(name: "Road", adding: ["a", "b", "c"])

        #expect(await rig.playlists.log.calls.contains(.add(["a", "b", "c"], "new")))
        guard case .done(let created) = outcome else {
            Issue.record("not created")
            return
        }
        #expect(created.text == "Created Road. Added 2 songs to Road. 1 already there.")
    }

    @Test("a playlist is still made when adding its tracks fails, and the person is told")
    func createAddFails() async {
        await rig.playlists.onAdd { _, _ in .failure(.offline) }
        let playlists = model()

        let outcome = await playlists.create(name: "Road", adding: ["a"])

        guard case .done(let created) = outcome else {
            Issue.record("not created")
            return
        }
        #expect(created.addFailed)
        #expect(created.text.contains("the songs could not be added"))
    }

    @Test("a second change while one is in flight sends nothing")
    func busy() async throws {
        let gate = Gate()
        await rig.playlists.onCreate { name, _ in
            await gate.pass()
            return .success(Playlist(id: "p", name: name, trackCount: 0))
        }
        let playlists = model()

        let first = Task { await playlists.create(name: "Road") }
        try await rig.playlists.log.waitForCalls(1)
        let second = await playlists.create(name: "Gym")
        let rename = await playlists.rename(Fixture.playlist("p"), to: "Other")
        await gate.open()
        _ = await first.value

        #expect(second == .busy)
        #expect(rename == .busy)
        let calls = await rig.playlists.log.calls
        #expect(calls.filter { $0 != .list(PlaylistListRequest()) }.count == 1)
    }

    @Test("a rename to the same or an empty name is refused before the server")
    func renameRules() async {
        let playlists = model()
        let playlist = Fixture.playlist("p", name: "Road")
        let same = await playlists.rename(playlist, to: " Road ")
        #expect(same == .rejected("That is already its name."))
        let empty = await playlists.rename(playlist, to: "")
        #expect(empty == .rejected("Give the playlist a name."))
        #expect(await rig.playlists.log.calls.isEmpty)

        let renamed = await playlists.rename(playlist, to: "Gym")
        #expect(renamed == .done(Playlist(id: "p", name: "Gym", trackCount: 0)))
        #expect(await rig.playlists.log.calls.first == .rename("p", "Gym"))
    }

    @Test("adding and removing are one batch call each, and an empty choice sends nothing")
    func batches() async {
        let playlists = model()
        let playlist = Fixture.playlist("p")

        let added = await playlists.addTracks(["a", "b"], to: playlist)
        #expect(added == .done(AddOutcome(added: 2, skipped: 0)))
        #expect(isDone(await playlists.removeTracks(["a", "b"], from: playlist)))
        let noAdd = await playlists.addTracks([], to: playlist)
        #expect(noAdd == .rejected("Choose a song to add."))
        let noRemove = await playlists.removeTracks([], from: playlist)
        #expect(rejection(noRemove) == "Choose a song to remove.")

        let writes = await rig.playlists.log.calls.filter {
            switch $0 {
            case .add, .remove: return true
            default: return false
            }
        }
        #expect(writes == [.add(["a", "b"], "p"), .remove(["a", "b"], "p")])
    }

    @Test("a failed add says which playlist and why")
    func addFails() async {
        await rig.playlists.onAdd { _, _ in .failure(.refused(.unauthorized)) }
        let outcome = await model().addTracks(["a"], to: Fixture.playlist("p", name: "Road"))
        #expect(
            outcome
                == .rejected(
                    "Couldn't add to the playlist. Your session has ended. Sign in again. Try again."
                ))
    }

    @Test("deleting drops the playlist, and one already gone counts as deleted")
    func deletes() async throws {
        await rig.playlists.onList { _ in
            .success(GroupPage(items: [Fixture.playlist("p"), Fixture.playlist("q")], total: 2))
        }
        let playlists = model()
        await playlists.list.load()

        #expect(isDone(await playlists.delete(Fixture.playlist("p"))))
        #expect(playlists.list.items.map(\.id) == ["q"])

        await rig.playlists.onDelete { _ in .failure(.refused(.notFound)) }
        #expect(isDone(await playlists.delete(Fixture.playlist("q"))))
        #expect(playlists.list.items.isEmpty)

        await rig.playlists.onDelete { _ in .failure(.refused(.server)) }
        let failed = await playlists.delete(Fixture.playlist("z", name: "Zed"))
        #expect(rejection(failed) == "Couldn't delete Zed. The server had a problem. Try again.")
    }

    @Test("playlists page by offset in the order the server was asked for")
    func paging() async throws {
        await rig.playlists.onList { request in
            request.offset == 0
                ? .success(GroupPage(items: [Fixture.playlist("p")], total: 2))
                : .success(GroupPage(items: [Fixture.playlist("q")], total: 2))
        }
        let library = rig.feature.makeLibraryModel()
        library.setSort(.alphabetical)
        await library.loadIfNeeded()
        let list = try #require(library.playlists)
        await list.loadMore()

        #expect(list.items.map(\.id) == ["p", "q"])
        #expect(
            await rig.playlists.log.calls == [
                .list(PlaylistListRequest(sort: .alphabetical, offset: 0)),
                .list(PlaylistListRequest(sort: .alphabetical, offset: 1)),
            ])
    }

    @Test("a playlist page loads its tracks and keeps them when a later look fails")
    func detail() async {
        let detail = PlaylistDetail(
            playlist: Fixture.playlist("p"),
            totalDurationSeconds: 60,
            tracks: Fixture.tracks(1...2)
        )
        await rig.playlists.onDetail { _ in .success(detail) }
        let model = rig.feature.makePlaylistDetail(id: "p", playlists: self.model())

        await model.loadIfNeeded()
        #expect(model.state == .loaded(detail))

        await rig.playlists.onDetail { _ in .failure(.offline) }
        await model.refresh()
        #expect(model.state == .loaded(detail))

        await model.load()
        #expect(model.state == .failed(.offline))
    }

    @Test("a change on the playlist's page goes through the list model and reads the page again")
    func detailChanges() async throws {
        let counter = Counter()
        await rig.playlists.onDetail { _ in
            let reads = await counter.next()
            return .success(
                PlaylistDetail(
                    playlist: Fixture.playlist("p", name: reads < 2 ? "Mix" : "Road"),
                    totalDurationSeconds: 60,
                    tracks: Fixture.tracks(1...2)))
        }
        let model = rig.feature.makePlaylistDetail(id: "p", playlists: self.model())
        #expect(rejection(await model.add(["x"])) == PlaylistDetailModel.notLoaded)
        await model.load()

        #expect(rejection(await model.rename(to: "  ")) == "Give the playlist a name.")
        #expect(isDone(await model.rename(to: "Road")))
        #expect(model.playlist?.name == "Road")

        #expect(isDone(await model.remove(Fixture.track("t1"))))
        #expect(isDone(await model.add(["t9"])))
        #expect(
            await rig.playlists.log.calls.filter {
                if case .detail = $0 { return false }
                if case .list = $0 { return false }
                return true
            } == [.rename("p", "Road"), .remove(["t1"], "p"), .add(["t9"], "p")])
    }

    @Test("deleting from the playlist's page drops it from the list")
    func detailDelete() async throws {
        await rig.playlists.onList { _ in
            .success(GroupPage(items: [Fixture.playlist("p")], total: 1))
        }
        await rig.playlists.onDetail { _ in
            .success(
                PlaylistDetail(
                    playlist: Fixture.playlist("p"), totalDurationSeconds: 0, tracks: []))
        }
        let playlists = self.model()
        await playlists.list.load()
        let page = rig.feature.makePlaylistDetail(id: "p", playlists: playlists)
        await page.load()

        #expect(isDone(await page.delete()))
        #expect(playlists.list.items.isEmpty)
    }
}

private func isDone<Value>(_ outcome: PlaylistOutcome<Value>) -> Bool {
    if case .done = outcome { return true }
    return false
}

private func rejection<Value>(_ outcome: PlaylistOutcome<Value>) -> String? {
    if case .rejected(let text) = outcome { return text }
    return nil
}

final class KeySource: @unchecked Sendable {
    private let lock = NSLock()
    private var keys: [String]

    init(_ keys: [String]) {
        self.keys = keys
    }

    func next() -> String {
        lock.withLock { keys.isEmpty ? UUID().uuidString : keys.removeFirst() }
    }
}
