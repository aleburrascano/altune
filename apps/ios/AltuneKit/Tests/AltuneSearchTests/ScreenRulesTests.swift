import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("The screens show what the models decide", .timeLimit(.minutes(1)))
struct ScreenRulesTests {
    let rig = Rig()

    private func results(
        _ page: SearchPage, unreleased: [UnreleasedHit] = []
    ) async -> ResultsModel? {
        await rig.search.onSearch { _ in page }
        await rig.search.onUnreleased { _ in unreleased }
        let model = rig.searchModel()
        await model.submit("daft")
        return model.results
    }

    private func leaks(_ count: Int) -> [UnreleasedHit] {
        (0..<count).map { UnreleasedHit(identityKey: "leak-\($0)", title: "Leak \($0)") }
    }

    @Test("the unreleased chip shows only when unreleased songs were found or it is picked")
    func chips() async throws {
        let none = try #require(await results(Fixture.page([Fixture.track("t1")])))
        #expect(none.chips == [.all, .album, .track, .artist])
        none.select(.unreleased)
        #expect(none.chips == [.all, .album, .track, .artist, .unreleased])

        let found = try #require(
            await results(Fixture.page([Fixture.track("t1")]), unreleased: leaks(1)))
        #expect(found.chips == [.all, .album, .track, .artist, .unreleased])
    }

    @Test("a kind filter shows only that kind, and the all filter lists no kind")
    func filteredHits() async throws {
        let model = try #require(
            await results(Fixture.page([Fixture.track("t1"), Fixture.album("a1")])))
        #expect(model.filteredHits.isEmpty)
        model.select(.album)
        #expect(model.filteredHits == [Fixture.album("a1")])
    }

    @Test("a kind filter with nothing of its kind says none was found, and one with hits does not")
    func noneFound() async throws {
        let model = try #require(await results(Fixture.page([Fixture.track("t1")])))
        model.select(.album)
        #expect(model.noneFoundText == "No albums found.")
        model.select(.track)
        #expect(model.noneFoundText == nil)
    }

    @Test("results with no sections and no top result are shown as a plain list")
    func plainResults() async throws {
        let plain = try #require(await results(Fixture.page([Fixture.track("t1")])))
        #expect(plain.plainResults == [Fixture.track("t1")])

        let sectioned = try #require(
            await results(
                Fixture.page(
                    [Fixture.track("t1")],
                    sections: [
                        HitSection(kind: .track, hasMore: false, items: [Fixture.track("t1")])
                    ])))
        #expect(sectioned.plainResults.isEmpty)
    }

    @Test("a section previews its first five items")
    func sectionPreview() {
        let items = (1...7).map { Fixture.track("t\($0)") }
        let section = HitSection(kind: .track, hasMore: false, items: items)
        #expect(section.previewItems == Array(items.prefix(5)))
    }

    @Test("the unreleased preview holds three songs and says when there are more")
    func unreleasedPreview() async throws {
        let three = try #require(await results(Fixture.page([]), unreleased: leaks(3)))
        #expect(three.unreleasedView(isPreview: true) == .preview(leaks(3), hasMore: false))

        let four = try #require(await results(Fixture.page([]), unreleased: leaks(4)))
        #expect(
            four.unreleasedView(isPreview: true)
                == .preview(Array(leaks(4).prefix(3)), hasMore: true))
        #expect(four.unreleasedView(isPreview: false) == .rows(leaks(4)))
    }

    @Test("load more shows while a next page exists, and its words follow the page load")
    func loadMore() async throws {
        let last = try #require(await results(Fixture.page([Fixture.track("t1")])))
        #expect(!last.showsLoadMore)
        #expect(last.loadMoreTitle == Strings.Library.LoadMore.action)

        let more = try #require(
            await results(Fixture.page([Fixture.track("t1")], hasMore: true)))
        #expect(more.showsLoadMore)
    }

    @Test("a pick names its place in the list, whether it is the top result, and the search")
    func pick() async throws {
        let top = Hit(kind: .track, title: "Top", resultSignature: "sig-top")
        let other = Hit(kind: .track, title: "Other", resultSignature: "sig-other")
        let page = SearchPage(
            query: "daft", searchID: "search-9", topResult: top, results: [other, top])
        let model = try #require(await results(page))

        let picked = model.pick(top)
        #expect(picked.position == 1)
        #expect(picked.wasTopResult)
        #expect(picked.searchID == "search-9")
        #expect(picked.among == [other, top])
        #expect(!model.pick(other).wasTopResult)
    }

    @Test("the featuring fact carries the guests as links, the other facts carry none")
    func featuringLinks() {
        let hit = Hit(
            kind: .track, title: "Song", album: "Discovery",
            featuredArtists: ["Romanthony", "Todd Edwards"])

        let facts = hit.facts(enrichment: Enrichment(releaseYear: nil, lookedUpGuests: []))

        #expect(facts.first { !$0.links.isEmpty }?.links == ["Romanthony", "Todd Edwards"])
        #expect(facts.filter { !$0.links.isEmpty }.count == 1)
    }

    @Test("a row's save value names its state and what that state means")
    func saveState() async throws {
        let rows = rig.rowActions()
        let gate = Gate()
        await rig.library.hold(behind: gate)
        let hit = Fixture.track("t1")
        #expect(rows.row(for: hit, at: 0).save?.state == .add)

        let save = Task { await rows.save(hit) }
        try await rig.library.log.waitForCalls(1)
        let busy = try #require(rows.row(for: hit, at: 0).save)
        #expect(busy.state == .saving)
        #expect(busy.explanation == Strings.Search.Ownership.Saving.status)
        await gate.open()
        await save.finished()
    }

    @Test("an unreleased row shows as saving while its save runs")
    func unreleasedSaving() async throws {
        let rows = rig.rowActions()
        let gate = Gate()
        await rig.library.hold(behind: gate)
        let leak = UnreleasedHit(
            identityKey: "leak", title: "Leak", artistName: "Daft Punk",
            audioLinks: [Fixture.source("leak")])
        #expect(rows.unreleasedRow(leak).card == .add)
        #expect(rows.unreleasedRow(leak).saveTitle == Strings.Search.Unreleased.Save.action)

        let save = Task { await rows.save(rows.unreleasedRow(leak).saveHit) }
        try await rig.library.log.waitForCalls(1)
        #expect(rows.unreleasedRow(leak).card == .saving)
        await gate.open()
        await save.finished()
    }

    @Test("the album's play and save-all words count the playable and unsaved tracks")
    func albumTitles() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(
            albumTracks: .success(
                HitList(items: [
                    Fixture.track("t1", owned: Fixture.owned(.ready)), Fixture.track("t2"),
                ])))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))

        await model.load()
        model.stopPolling()

        #expect(model.buttons.playTitle == Strings.Search.Album.PlayAll.action(count: 1))
        #expect(model.buttons.saveAllTitle == Strings.Search.Album.SaveAll.action(count: 1))
    }

    @Test("a favourite added on a detail page shows on the search rows at once")
    func oneFavouritesOwner() async throws {
        let feature = rig.feature
        let search = feature.makeSearchModel()
        let hit = Fixture.track("t1")
        await search.appear()
        let target = try #require(DetailTarget(hit: hit))
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        let detail = feature.makeTrackDetail(target)

        await detail.rows.toggleFavorite(hit)

        #expect(search.rows.row(for: hit, at: 0).favorite.isOn)
        detail.stopPolling()
    }
}
