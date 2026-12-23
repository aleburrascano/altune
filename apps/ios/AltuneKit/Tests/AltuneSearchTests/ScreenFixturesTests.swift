import AltuneAuthTesting
import AltuneSearch
import AltuneSearchTesting
import Foundation
import Testing

@MainActor
@Suite("The screen fixtures reach every page", .timeLimit(.minutes(1)))
struct ScreenFixturesTests {
    private let clock = ManualWallClock(start: Rig.start)

    private var feature: SearchFeature {
        SearchFeature(
            servers: ScreenFixtures.servers(),
            device: SearchDevice(playback: RecordingPlayback(), clock: clock),
            reporting: SearchReporting(signals: .silent, makeEventID: { Rig.eventID }))
    }

    private func results() async throws -> (SearchModel, ResultsModel) {
        let model = feature.makeSearchModel()
        await model.submit(ScreenFixtures.query)
        return (model, try #require(model.results))
    }

    @Test("the fixture's search answers with a top result, sections and unreleased hits")
    func searchAnswers() async throws {
        let (_, results) = try await results()

        #expect(results.view == .results)
        #expect(results.firstPage?.topResult?.title == ScreenFixtures.artistName)
        #expect(results.firstPage?.sections.map(\.kind) == [.album, .track, .artist])
        #expect(results.firstPage?.sections[1].seeAllFilter == .track)
        #expect(
            results.unreleasedList.shownTitles
                == [ScreenFixtures.unreleasedTitle, "Studio Sketch"])
    }

    @Test("every album, track and artist of the fixture opens its own page")
    func everyHitResolves() async throws {
        let (_, results) = try await results()
        var hits: [Hit] = []
        for filter in [ResultsFilter.album, .track, .artist] {
            results.select(filter)
            hits += results.filteredHits
        }
        #expect(!hits.isEmpty)

        for hit in hits {
            let target = try #require(DetailTarget(hit: hit))
            let phase = await feature.openedPhase(of: target)
            #expect(phase == .ready(hit), "\(hit.title) did not resolve")
        }
    }

    @Test("the fixture's unreleased list is filtered by q and has a track with versions")
    func unreleasedQuery() async throws {
        let (_, results) = try await results()
        let artist = try #require(results.firstPage?.topResult)
        let model = feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))

        await model.load()

        try #require(
            model.view.rows.map(\.title) == [ScreenFixtures.unreleasedTitle, "Studio Sketch"])
        try #require(model.view.rows.first?.versionsText == "3 versions")
        try #require(model.view.rows.last?.versionsText == nil)
        let sleeping = clock.pendingDeadlines.count

        model.edit("studio")
        try await clock.waitForSleepers(sleeping + 1)
        clock.advance(by: 0.25)
        await model.settled()

        #expect(model.view.rows.map(\.title) == ["Studio Sketch"])
    }
}

extension ScreenFixturesTests {
    @Test("the paged album library shows its next 50 songs once its last row appears")
    func pagedLibrary() async throws {
        let library = try await albumLibrary(.paged)

        await library.rowAppeared("p100")

        #expect(library.view.shownIDs?.count == 150)
        #expect(library.view.shownIDs?.last == "p150")
        #expect(library.view.shownEnd == .nothing)
    }

    @Test("the album library whose next page fails ends in a retry row once its last row appears")
    func libraryWithAFailingNextPage() async throws {
        let library = try await albumLibrary(.nextPageFails)

        await library.rowAppeared("p100")

        #expect(library.view.shownIDs?.count == 100)
        #expect(
            library.view.shownEnd
                == .retry("Couldn't load more. You seem to be offline. Try again."))
    }

    private func albumLibrary(
        _ scene: ScreenFixtures.LibraryScene
    ) async throws -> LibraryTracks {
        let feature = SearchFeature(
            servers: ScreenFixtures.servers(library: scene),
            device: SearchDevice(playback: RecordingPlayback(), clock: clock),
            reporting: SearchReporting(signals: .silent, makeEventID: { Rig.eventID }))
        let model = feature.makeSearchModel()
        await model.submit(ScreenFixtures.query)
        let album = try #require(
            model.results?.firstPage?.results.first {
                $0.kind == .album && $0.title == ScreenFixtures.albumTitle
            })
        let page = feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await page.load()
        page.stopPolling()
        let library = try #require(page.library.tracks)
        #expect(library.view.shownIDs?.count == 100)
        return library
    }
}

extension SearchFeature {
    @MainActor
    fileprivate func openedPhase(of target: DetailTarget) async -> ResolutionPhase {
        switch target.kind {
        case .track:
            let page = makeTrackDetail(target)
            await page.load()
            page.stopPolling()
            return page.resolution.phase
        case .album:
            let page = makeAlbumDetail(target)
            await page.load()
            page.stopPolling()
            return page.resolution.phase
        case .artist:
            let page = makeArtistDetail(target)
            await page.load()
            return page.resolution.phase
        }
    }
}
