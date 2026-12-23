import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private func isList(_ call: FakeFavoritesServer.Call) -> Bool {
    call == .list
}

@MainActor
@Suite(
    "Every list a page reads lands in the order asked, and a cancelled read changes nothing",
    .timeLimit(.minutes(1)))
struct ReadSweepTests {
    let rig = Rig()

    @Test(
        "a pull's favourites read that lands after a remove's read does not bring the removed one back"
    )
    func favoritesReadInOrder() async throws {
        let first = FavoriteFixtures.entry("A", .track)
        let second = FavoriteFixtures.entry("B", .track)
        await rig.favorites.holding([first, second])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.favorites.log.waitForCalls(2, matching: isList)
        let removing = Task { await model.remove(first) }
        try await eventually { model.state.value?.groups.flatMap(\.entries).map(\.title) == ["B"] }
        await gate.open()
        await pulling.finished()
        await removing.finished()

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["B"])
    }

    @Test("a cancelled enrichment read is asked again when the page comes back")
    func enrichmentAskedAgain() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        await rig.detail.set(releaseYear: .failure(.cancelled))
        let model = rig.feature.makeTrackDetail(try Rig.target(track))
        await model.load()
        model.stopPolling()
        await rig.detail.set(releaseYear: .success(1999))

        await model.load()
        model.stopPolling()

        #expect(
            track.facts(enrichment: model.enrichment.enrichment).first { $0.label == "Year" }?.value
                == "1999")
    }

    @Test("a save's read waiting behind a pull still runs when the pull is cancelled")
    func saveReadOutlivesAPull() async throws {
        let track = Fixture.track("t1")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let model = rig.searchModel()
        await model.submit("daft")
        let gate = Gate()
        let counter = Counter()
        await rig.search.onSearch { _ in
            if await counter.next() == 1 { await gate.pass() }
            if Task.isCancelled { return .failure(.cancelled) }
            return .success(Fixture.page([saved]))
        }

        let pulling = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(
            2,
            matching: { $0.isSearch })
        let saving = Task { await model.rows.save(track) }
        try await rig.library.log.waitForCalls(1)
        try await rig.search.log.waitForCalls(
            3,
            matching: { $0.isUnreleased })
        pulling.cancel()
        await pulling.finished()
        await saving.finished()
        model.disappear()

        #expect(!model.rows.isSaving(track))
    }

    @Test("a cancelled refresh leaves a failed list's message on screen")
    func cancelledKeepsAFailedList() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        await rig.detail.set(related: .failure(.refused(.server)))
        let model = rig.feature.makeTrackDetail(try Rig.target(track))
        await model.load()
        model.stopPolling()
        await rig.detail.set(related: .failure(.cancelled))

        await model.refresh()
        model.stopPolling()

        #expect(model.related.view == .error("Couldn't load. The server had a problem. Try again."))
    }
}
