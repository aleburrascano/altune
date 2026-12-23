import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("A result row saves, retries, favourites and plays", .timeLimit(.minutes(1)))
struct RowActionsTests {
    let rig = Rig()

    @Test("saving a track sends the hit as a new track")
    func saveSendsNewTrack() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")

        await rows.save(hit)

        #expect(await rig.library.log.calls == [.add(.fixtureSong("t1"))])
        #expect(rows.row(for: hit, at: 0).error == nil)
    }

    @Test("a second save of the same track while the first is in flight sends nothing")
    func saveCannotRunTwice() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        let gate = Gate()
        await rig.library.hold(behind: gate)

        let first = Task { await rows.save(hit) }
        try await rig.library.log.waitForCalls(1)
        #expect(rows.isSaving(hit))
        await ended { await rows.save(hit) }
        await gate.open()
        await first.finished()

        #expect(await rig.library.log.calls.count == 1)
        #expect(!rows.isSaving(hit))
    }

    @Test("a save that is refused keeps the row, says what happened and can be tried again")
    func saveFailureCanBeRetried() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rig.library.fail(with: .refused(.server))

        await rows.save(hit)

        #expect(
            rows.row(for: hit, at: 0).error
                == "Couldn't save. The server had a problem. Try again.")
        #expect(!rows.isSaving(hit))
        await rig.library.fail(with: nil)
        await rows.save(hit)
        #expect(rows.row(for: hit, at: 0).error == nil)
        #expect(await rig.library.log.calls.count == 2)
    }

    @Test(
        "each way a save can fail has its own words",
        arguments: [
            (
                RequestFailure.timedOut,
                "Couldn't save. The server took too long to answer. Try again."
            ),
            (.offline, "Couldn't save. You seem to be offline. Try again."),
            (
                .refused(.unauthorized),
                "Couldn't save. Your session has ended. Sign in again. Try again."
            ),
            (.refused(.rateLimited), "Couldn't save. Too many requests. Wait a moment. Try again."),
            (
                .unreadableReply,
                "Couldn't save. Altune sent a reply this app can't read. Try again."
            ),
        ]
    )
    func saveFailureWords(failure: RequestFailure, text: String) async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rig.library.fail(with: failure)

        await rows.save(hit)

        #expect(rows.row(for: hit, at: 0).error == text)
    }

    @Test("a save the person walked away from shows no failure")
    func cancelledSaveIsSilent() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rig.library.fail(with: .cancelled)

        await rows.save(hit)

        #expect(rows.row(for: hit, at: 0).error == nil)
    }

    @Test("a failed download is retried by track id, not added again")
    func retryUsesTheOwnedTrack() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1", owned: Fixture.owned(.failed, id: "u9"))

        await rows.save(hit)

        #expect(await rig.library.log.calls == [.retry("u9")])
    }

    @Test("a failed retry says retry, not save")
    func retryFailureWords() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1", owned: Fixture.owned(.failed))
        await rig.library.fail(with: .refused(.conflict))

        await rows.save(hit)

        #expect(
            rows.row(for: hit, at: 0).error
                == "Couldn't retry. That is not allowed right now. Try again.")
    }

    @Test(
        "a track that is downloading, saved or already known cannot be saved again",
        arguments: [OwnedStatus.pending, .ready, .unknown]
    )
    func ownedTracksAreNotSaved(status: OwnedStatus) async {
        let rows = rig.rowActions()

        await rows.save(Fixture.track("t1", owned: Fixture.owned(status)))

        #expect(await rig.library.log.calls.isEmpty)
    }

    @Test("a favourite shows at once and is sent to the server")
    func favouriteIsOptimistic() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rows.loadFavorites()
        #expect(!rows.row(for: hit, at: 0).favorite.isOn)
        let gate = Gate()
        await rig.favorites.holdChanges(behind: gate)

        let toggle = Task { await rows.toggleFavorite(hit) }
        try await rig.favorites.log.waitForCalls(2)
        #expect(rows.row(for: hit, at: 0).favorite.isOn)
        #expect(rows.row(for: hit, at: 0).favorite.isEnabled == false)
        #expect(rows.row(for: hit, at: 0).favorite.isWorking)
        await gate.open()
        await toggle.finished()
        #expect(!rows.row(for: hit, at: 0).favorite.isWorking)

        let ref = FavoriteRef(
            kind: .track, title: "Song t1", subtitle: "Daft Punk",
            imageURL: URL(string: "https://img.altune.test/t1.jpg"), source: Fixture.source("t1"))
        #expect(await rig.favorites.log.calls.contains(.add(ref)))
        #expect(rows.row(for: hit, at: 0).error == nil)
    }

    @Test("a favourite is sent with the hit's first source")
    func favouriteSendsSource() async {
        let rows = rig.rowActions()
        let hit = Hit(
            kind: .album, title: "Discovery", favoriteKey: "fav-discovery",
            sources: [
                HitSource(provider: "itunes", externalID: "i9"),
                HitSource(provider: "deezer", externalID: "d2"),
            ])
        await rows.loadFavorites()

        await rows.toggleFavorite(hit)

        let sent = await rig.favorites.log.calls.filter { $0 != .list }
        #expect(
            sent == [
                .add(
                    FavoriteRef(
                        kind: .album, title: "Discovery", subtitle: nil, imageURL: nil,
                        source: HitSource(provider: "itunes", externalID: "i9")))
            ])
    }

    @Test("a hit with no source is favourited with no source")
    func favouriteWithoutSource() async {
        let rows = rig.rowActions()
        let hit = Hit(kind: .track, title: "Odd", favoriteKey: "fav-odd")
        await rows.loadFavorites()

        await rows.toggleFavorite(hit)

        let sent = await rig.favorites.log.calls.filter { $0 != .list }
        #expect(
            sent == [.add(FavoriteRef(kind: .track, title: "Odd", subtitle: nil, imageURL: nil))])
    }

    @Test("a favourite the server refuses goes back and says so")
    func favouriteFailureReverts() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rows.loadFavorites()
        await rig.favorites.failChanges(with: .refused(.server))

        await rows.toggleFavorite(hit)

        #expect(!rows.row(for: hit, at: 0).favorite.isOn)
        #expect(
            rows.row(for: hit, at: 0).error
                == "Couldn't favourite \(hit.title). The server had a problem. Try again.")
        #expect(rows.row(for: hit, at: 0).favorite.isEnabled)
    }

    @Test("a favourite is removed when the hit already is one")
    func favouriteRemoves() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rig.favorites.holding([
            FavoriteEntry(
                key: "daft punk|song t1",
                ref: FavoriteRef(
                    kind: .track, title: hit.title, subtitle: nil,
                    imageURL: nil))
        ])
        await rows.loadFavorites()
        #expect(rows.row(for: hit, at: 0).favorite.isOn)

        await rows.toggleFavorite(hit)

        let ref = FavoriteRef(
            kind: .track, title: "Song t1", subtitle: "Daft Punk",
            imageURL: URL(string: "https://img.altune.test/t1.jpg"), source: Fixture.source("t1"))
        #expect(await rig.favorites.log.calls.filter { $0 != .list } == [.remove(ref)])
    }

    @Test("a hit with no favourite key cannot be favourited")
    func noFavouriteKey() async {
        let rows = rig.rowActions()
        let hit = Hit(kind: .track, title: "No key")

        await rows.toggleFavorite(hit)

        #expect(await rig.favorites.log.calls.isEmpty)
        #expect(rows.row(for: hit, at: 0).favorite.isEnabled == false)
    }

    @Test("playing an owned track asks the player for that track and shows its notice")
    func playsOwnedTrack() {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1", owned: Fixture.owned(.ready, id: "u1"))

        rows.play(hit)

        let track = PlayTrack(
            trackID: "u1", title: "Song t1", artist: "Daft Punk",
            artworkURL: URL(string: "https://img.altune.test/t1.jpg"), durationSeconds: 245)
        #expect(rig.playback.requests == [.library(tracks: [track])])
        #expect(rows.notice == "player coming")
    }

    @Test("a track that is not owned plays its preview")
    func playsPreview() throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1", preview: true)

        rows.play(hit)

        let url = try #require(URL(string: "https://preview.altune.test/t1.mp3"))
        #expect(rig.playback.requests == [.preview(url: url, title: hit.title)])
    }

    @Test("a track with nothing to play asks the player for nothing")
    func nothingToPlay() {
        let rows = rig.rowActions()

        rows.play(Fixture.track("t1"))

        #expect(rig.playback.requests.isEmpty)
        #expect(rows.notice == nil)
    }
}

extension RowActionsTests {
    @Test("a playlist hit is favourited and unfavourited under kind playlist")
    func playlistHitFavourite() async {
        let rows = rig.rowActions()
        let hit = Hit(
            kind: .playlist, title: "Mix",
            favoriteKey: FakeFavoritesServer.key(kind: .playlist, title: "Mix", subtitle: nil))
        await rows.loadFavorites()

        await rows.toggleFavorite(hit)
        let afterAdd = rows.row(for: hit, at: 0).favorite.isOn
        await rows.toggleFavorite(hit)

        let sent = await rig.favorites.log.calls.filter { $0 != .list }
        let mix = FavoriteRef(
            kind: .playlist, title: "Mix", subtitle: nil, imageURL: nil, section: .playlist)
        #expect(afterAdd)
        #expect(!rows.row(for: hit, at: 0).favorite.isOn)
        #expect(sent == [.add(mix), .remove(mix)])
    }
}

extension RowActionsTests {
    @Test("a save of another track keeps the failure of the save before it")
    func secondSaveKeepsFirstFailure() async {
        let rows = rig.rowActions()
        let failed = Fixture.track("t1")
        let saved = Fixture.track("t2")
        await rig.library.failAdding(titles: ["Song t1"])
        await rows.save(failed)

        await rows.save(saved)

        #expect(
            rows.row(for: failed, at: 0).error
                == "Couldn't save. The server had a problem. Try again.")
        #expect(rows.row(for: saved, at: 1).error == nil)
    }

    @Test("favourites reads land in the order asked, so an older answer never undoes a newer one")
    func favouriteReloadsDoNotRace() async throws {
        let rows = rig.rowActions()
        let first = Fixture.track("t1")
        let second = Fixture.track("t2")
        await rows.loadFavorites()
        let older = Gate()
        let newer = Gate()
        await rig.favorites.holdNextList(behind: older)
        await rig.favorites.holdNextList(behind: newer)

        let firstToggle = Task { await rows.toggleFavorite(first) }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        let secondToggle = Task { await rows.toggleFavorite(second) }
        try await rig.favorites.log.waitForCalls(
            2,
            matching: {
                if case .add = $0 { return true }
                return false
            })
        await older.open()
        await newer.open()
        await firstToggle.finished()
        await secondToggle.finished()

        #expect(rows.row(for: first, at: 0).favorite.isOn)
        #expect(rows.row(for: second, at: 0).favorite.isOn)
    }
}

extension RowActionsTests {
    @Test("a refused favourite goes back before the list is read again")
    func favouriteRevertsAtOnce() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rows.loadFavorites()
        await rig.favorites.failChanges(with: .refused(.server))
        let reload = Gate()
        await rig.favorites.holdNextList(behind: reload)

        let toggle = Task { await rows.toggleFavorite(hit) }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })

        #expect(!rows.row(for: hit, at: 0).favorite.isOn)
        await reload.open()
        await toggle.finished()
    }

    @Test("two tracks with the same name are saved apart by their identity")
    func savesApartByIdentity() async throws {
        let rows = rig.rowActions()
        let first = Fixture.track("t1", title: "Same")
        let second = Fixture.track("t2", title: "Same")
        let gate = Gate()
        await rig.library.hold(behind: gate)

        let saving = Task { await rows.save(first) }
        try await rig.library.log.waitForCalls(1)

        #expect(!rows.isSaving(second))
        #expect(rows.row(for: second, at: 0).save?.state == .add)
        await gate.open()
        await saving.finished()
    }
}
