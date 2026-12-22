import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct AddTracksModelTests {
    let rig = Rig()

    private func model() async -> (AddTracksModel, PlaylistDetailModel) {
        await rig.library.onTracks { _, request in
            let items = request.query == "daft" ? [Fixture.track("t2")] : Fixture.tracks(1...2)
            return .success(Fixture.page(items))
        }
        let detail = PlaylistDetail(
            playlist: Fixture.playlist("p"), totalDurationSeconds: 0, tracks: [])
        await rig.playlists.onDetail { _ in .success(detail) }
        let page = rig.feature.makePlaylistDetail(
            id: "p", playlists: rig.feature.makePlaylistsModel())
        await page.load()
        return (rig.feature.makeAddTracks(to: page), page)
    }

    @Test("a search waits for typing to pause, then shows what matches")
    func searchWaitsForThePause() async throws {
        let (model, _) = await model()
        await model.search("")
        #expect(model.tracks.list.items.count == 2)

        let typing = Task { await model.search("daft") }
        try await rig.clock.waitForSleepers(1)
        #expect(model.tracks.list.items.count == 2)

        rig.clock.advance(by: AddTracksModel.debounce)
        await typing.value

        #expect(model.tracks.list.items.map(\.id) == ["t2"])
    }

    @Test("typing again before the pause ends asks for the last text only")
    func laterTypingWins() async throws {
        let (model, _) = await model()
        await model.search("")

        let first = Task { await model.search("daf") }
        try await rig.clock.waitForSleepers(1)
        first.cancel()
        await first.value
        let second = Task { await model.search("daft") }
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: AddTracksModel.debounce)
        await second.value

        #expect(model.tracks.list.items.map(\.id) == ["t2"])
    }

    @Test("what was chosen stays chosen through a new search")
    func choiceSurvivesSearch() async throws {
        let (model, _) = await model()
        await model.search("")
        model.toggle("t1")
        model.toggle("t3")
        model.toggle("t3")

        let typing = Task { await model.search("daft") }
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: AddTracksModel.debounce)
        await typing.value

        #expect(model.chosen == ["t1"])
        #expect(model.isChosen("t1"))
        #expect(!model.isChosen("t2"))
    }

    @Test("adding says what it did and nothing is left to retry")
    func addSucceeds() async {
        let (model, page) = await model()
        await rig.playlists.onAdd { ids, _ in .success(AddOutcome(added: ids.count, skipped: 0)) }
        model.toggle("t1")
        model.toggle("t2")

        let notice = await model.add()

        let name = page.playlist?.name ?? ""
        #expect(
            notice == PlaylistRules.addedText(AddOutcome(added: 2, skipped: 0), playlistName: name))
        #expect(model.failure == nil)
        #expect(!model.isAdding)
    }

    @Test("a failed add says why and keeps the choice so it can be tried again")
    func addFails() async {
        let (model, _) = await model()
        await rig.playlists.onAdd { _, _ in .failure(.offline) }
        model.toggle("t1")

        let notice = await model.add()

        #expect(notice == nil)
        #expect(model.failure != nil)
        #expect(model.chosen == ["t1"])
        #expect(!model.isAdding)
    }

    @Test("a second add while one runs sends nothing and reports no failure")
    func noDoubleAdd() async throws {
        let (model, _) = await model()
        let gate = Gate()
        await rig.playlists.onAdd { ids, _ in
            await gate.pass()
            return .success(AddOutcome(added: ids.count, skipped: 0))
        }
        model.toggle("t1")
        let calls = await rig.playlists.log.calls.count

        let run = Task { await model.add() }
        try await rig.playlists.log.waitForCalls(calls + 1)
        try #require(model.isAdding)
        #expect(await model.add() == nil)
        #expect(model.failure == nil)
        #expect(await rig.playlists.log.calls.count == calls + 1)
        await gate.open()

        #expect(await run.value != nil)
        #expect(!model.isAdding)
    }

    @Test("nothing chosen sends nothing")
    func nothingChosen() async {
        let (model, _) = await model()
        #expect(await model.add() == nil)
        #expect(model.failure == nil)
    }
}
