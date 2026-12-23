import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Testing

private let failed = "Couldn't refresh. The server had a problem. Pull down to try again."

@MainActor
@Suite("A pull says what failed, and only a pull that works clears it", .timeLimit(.minutes(1)))
struct RefreshMessageTests {
    let rig = Rig()

    private func target(_ hit: Hit) throws -> DetailTarget {
        try #require(DetailTarget(hit: hit))
    }

    @Test("a saved track shown only in a section of the first page is read again")
    func sectionRowIsReadAgain() async throws {
        let first = Fixture.track("t1")
        let second = Fixture.track("t2")
        let saved = Fixture.track("t2", owned: Fixture.owned(.pending))
        let before = Fixture.page(
            [first], sections: [HitSection(kind: .track, hasMore: false, items: [second])])
        let after = Fixture.page(
            [first], sections: [HitSection(kind: .track, hasMore: false, items: [saved])])
        await rig.search.onSearch { _ in before }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await rig.search.onSearch { _ in after }

        await model.rows.save(second)
        results.stopPolling()

        #expect(results.firstPage?.sections.first?.previewItems == [saved])
        #expect(!model.rows.isSaving(second))
    }

    @Test("a results pull whose unreleased read fails says so")
    func resultsUnreleasedFailure() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await rig.search.onUnreleased { _ in .failure(.refused(.server)) }

        await results.refresh()
        results.stopPolling()

        #expect(results.refreshFailure == failed)
    }

    @Test("a cancelled refresh leaves a track page's failed pull message as it was")
    func cancelledKeepsTheMessage() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let model = rig.feature.makeTrackDetail(try target(track))
        await model.load()
        await rig.detail.set(related: .failure(.refused(.server)))
        await model.refresh()
        await rig.detail.set(related: .failure(.cancelled))

        await model.refresh()
        model.stopPolling()

        #expect(model.refreshFailure == failed)
    }

    @Test("an artist page shows a failed read even when another read was cancelled")
    func failureOverCancelled() async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let model = rig.feature.makeArtistDetail(try target(artist))
        await model.load()
        await rig.search.onSearch { _ in .failure(.cancelled) }
        await rig.detail.set(content: .failure(.refused(.server)))

        await model.refresh()

        #expect(model.refreshFailure == failed)
    }
}
