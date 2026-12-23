import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@Suite("Save all picks the tracks not yet saved and counts the outcome", .timeLimit(.minutes(1)))
struct SaveAllCoreTests {
    @Test("only a track the server does not list as owned in any state is left to save")
    func unsaved() {
        let tracks = [
            Fixture.track("t1"),
            Fixture.track("t2", owned: Fixture.owned(.ready)),
            Fixture.track("t3", owned: Fixture.owned(.pending)),
            Fixture.track("t4", owned: Fixture.owned(.failed)),
            Fixture.track("t5", owned: Fixture.owned(.unknown)),
            Fixture.album("a1"),
        ]

        #expect(SaveAll.unsaved(tracks).map(\.title) == ["Song t1"])
    }

    @Test("a track saved from an album takes the album's name, cover and year when it has none")
    func newTrackFromAlbum() {
        let album = Hit(kind: .album, title: "Discovery") {
            $0.imageURL = URL(string: "https://img.test/a.jpg")
            $0.year = 2001
        }
        let bare = Hit(kind: .track, title: "Aerodynamic") { $0.subtitle = "Daft Punk" }
        let own = Hit(kind: .track, title: "Digital Love") {
            $0.subtitle = "Daft Punk"
            $0.imageURL = URL(string: "https://img.test/t.jpg")
            $0.year = 2002
            $0.album = "Single"
        }

        let filled = NewTrack(hit: bare, from: album)
        let kept = NewTrack(hit: own, from: album)

        #expect(filled.album == "Discovery")
        #expect(filled.artworkURL == URL(string: "https://img.test/a.jpg"))
        #expect(filled.year == 2001)
        #expect(filled.artist == "Daft Punk")
        #expect(kept.album == "Single")
        #expect(kept.artworkURL == URL(string: "https://img.test/t.jpg"))
        #expect(kept.year == 2002)
    }

    @Test("the outcome says how many saved and how many failed")
    func text() {
        #expect(SaveAllOutcome(saved: 3, failed: 0).text == "Saved 3 to your library.")
        #expect(
            SaveAllOutcome(saved: 2, failed: 1).text
                == "Saved 2, but 1 could not be saved. Try again.")
    }
}

@MainActor
@Suite("Save all saves four at a time and can be pressed again", .timeLimit(.minutes(1)))
struct AlbumSaverTests {
    let rig = Rig()
    let album = Fixture.album("a1")

    private func page(_ tracks: [Hit]) async throws -> AlbumDetailModel {
        await rig.search.onSearch { [album] _ in Fixture.page([album]) }
        await rig.detail.set(albumTracks: .success(HitList(items: tracks)))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        return model
    }

    private func added() async -> [AddedTrack] {
        await rig.library.log.calls.compactMap(\.added)
    }

    private func albumCalls() async -> Int {
        await rig.detail.log.calls.filter {
            if case .albumTracks = $0 { return true }
            return false
        }.count
    }

    @Test("save all saves the tracks that are not owned, four at a time, and says how many")
    func savesBounded() async throws {
        let tracks = (1...6).map { Fixture.track("t\($0)") }
        let owned = Fixture.track("t9", owned: Fixture.owned(.ready, id: "u9"))
        let model = try await page(tracks + [owned])
        try #require(model.buttons.saveAllTitle == "Save 6")
        let gate = Gate()
        await rig.library.hold(behind: gate)

        let saving = Task { await model.saveAll() }
        try await rig.library.log.waitForCalls(4)
        try #require(model.saver.isSaving)
        await ended { await model.saveAll() }
        try #require(await added().count == 4)
        await gate.open()
        await saving.finished()

        #expect(await added().count == 6)
        #expect(await rig.library.concurrency.highest == 4)
        let sent = await added().sorted { $0.title < $1.title }
        #expect(sent == (1...6).map { AddedTrack.fixtureSong("t\($0)") })
        #expect(model.saver.message == "Saved 6 to your library.")
        #expect(!model.saver.isSaving)
    }

    @Test("the album's tracks are read again once saving ends")
    func refreshesAfterwards() async throws {
        let model = try await page([Fixture.track("t1")])
        try #require(await albumCalls() == 1)

        await model.saveAll()

        #expect(await albumCalls() == 2)
    }

    @Test("a track that fails is counted, and save all can be pressed again")
    func partialFailure() async throws {
        let tracks = (1...3).map { Fixture.track("t\($0)") }
        let model = try await page(tracks)
        await rig.library.failAdding(titles: ["Song t2"])
        await model.saveAll()
        try #require(model.saver.message == "Saved 2, but 1 could not be saved. Try again.")
        await rig.library.failAdding(titles: [])

        await model.saveAll()

        #expect(model.saver.message == "Saved 3 to your library.")
        #expect(await added().count == 6)
    }

    @Test("with nothing to save, save all sends nothing and says nothing")
    func nothingToSave() async throws {
        let model = try await page([Fixture.track("t1", owned: Fixture.owned(.ready))])

        await model.saveAll()

        #expect(await added().isEmpty)
        #expect(model.saver.message == nil)
        #expect(await albumCalls() == 1)
    }
}

extension AlbumSaverTests {
    @Test(
        "save all holds at most four in flight and counts every track as saved or failed",
        arguments: Seeded.saveBatches(seed: 4, count: 24)
    )
    func saveAllProperties(batch: SaveBatch) async throws {
        let tracks = (1...batch.size).map { Fixture.track("t\($0)") }
        let model = try await page(tracks)
        await rig.library.failAdding(titles: Set(batch.failing.map { "Song t\($0)" }))
        let gate = Gate()
        await rig.library.hold(behind: gate)
        let first = min(batch.size, 4)

        let saving = Task { await model.saveAll() }
        try await rig.library.log.waitForCalls(first)
        try #require(await added().count == first)
        await gate.open()
        await saving.finished()

        #expect(await added().count == batch.size)
        #expect(await rig.library.concurrency.highest <= 4)
    }

    @Test(
        "save all says how many saved and how many failed",
        arguments: [
            (SaveBatch(size: 1, failing: []), "Saved 1 to your library."),
            (SaveBatch(size: 7, failing: []), "Saved 7 to your library."),
            (SaveBatch(size: 5, failing: [2, 5]), "Saved 3, but 2 could not be saved. Try again."),
            (SaveBatch(size: 9, failing: [9]), "Saved 8, but 1 could not be saved. Try again."),
        ] as [(SaveBatch, String)]
    )
    func saveAllMessage(batch: SaveBatch, message: String) async throws {
        let tracks = (1...batch.size).map { Fixture.track("t\($0)") }
        let model = try await page(tracks)
        await rig.library.failAdding(titles: Set(batch.failing.map { "Song t\($0)" }))

        await model.saveAll()

        #expect(model.saver.message == message)
    }

    @Test("save all does not send again a track whose own save is still in flight")
    func saveAllSkipsATrackBeingSaved() async throws {
        let tracks = [Fixture.track("t1"), Fixture.track("t2")]
        let model = try await page(tracks)
        let gate = Gate()
        await rig.library.hold(behind: gate)

        let single = Task { await model.rows.save(tracks[0]) }
        try await rig.library.log.waitForCalls(1)
        let all = Task { await model.saveAll() }
        try await rig.library.log.waitForCalls(2)
        await gate.open()
        await single.finished()
        await all.finished()

        #expect(
            await rig.library.log.calls == [.add(.fixtureSong("t1")), .add(.fixtureSong("t2"))])
    }

    @Test("save all counts as failed every asked track that was not added, and keeps album order")
    func saveAllCounts() {
        let album = Fixture.album("a1")
        let unsaved = [Fixture.track("t1"), Fixture.track("t2"), Fixture.track("t3")]

        #expect(SaveAllOutcome(asked: 3, added: 2) == SaveAllOutcome(saved: 2, failed: 1))
        #expect(SaveAll.added([2, 0], of: unsaved) == [unsaved[0], unsaved[2]])
        #expect(SaveAll.batch(unsaved, from: album).count == 3)
    }
}

extension AlbumSaverTests {
    @Test("tracks save all added are not offered again when the album could not be read again")
    func saveAllGuardsWhenTheReadFails() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1"), Fixture.track("t2")]
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(albumTracks: .success(HitList(items: tracks)))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        model.stopPolling()
        await rig.detail.set(albumTracks: .failure(.refused(.server)))

        await model.saveAll()
        await model.saveAll()
        model.stopPolling()

        #expect(await rig.library.log.calls.count == 2)
        #expect(model.rows.row(for: tracks[0], at: 0).save?.state == .saving)
    }
}
