import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("A failure the person does not see is reported once", .timeLimit(.minutes(1)))
struct SearchFailureReportTests {
    private let rig = Rig()
    private let seen = Seen()

    private var feature: SearchFeature {
        SearchFeature(
            servers: SearchServers(
                search: rig.search, detail: rig.detail, favorites: rig.favorites,
                library: rig.library),
            playback: rig.playback, clock: rig.clock, signals: seen.signals,
            makeEventID: { Rig.eventID })
    }

    @Test("a search that cannot be recorded is reported once as a write, and its results show")
    func recordFails() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onRecord { _ in .failure(.offline) }
        let model = feature.makeSearchModel()

        await model.submit("daft punk")

        #expect(seen.reports == [.recordSearch])
        #expect(seen.reportedAbout == [nil])
        #expect(SearchWork.recordSearch.isWrite)
        #expect(try #require(model.results).hits.map(\.title) == ["Song t1"])
    }

    @Test("a look again that fails is reported once and keeps the results shown")
    func refreshFails() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = feature.makeSearchModel()
        await model.submit("daft punk")
        let results = try #require(model.results)
        await rig.search.onSearch { _ in .failure(.timedOut) }

        await results.refresh()

        #expect(seen.reports == [.refreshResults])
        #expect(seen.reportedAbout == ["search-1"])
        #expect(!SearchWork.refreshResults.isWrite)
        #expect(results.hits.map(\.title) == ["Song t1"])
    }

    @Test("a look again the person walked away from is not reported")
    func cancelledRefreshIsQuiet() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = feature.makeSearchModel()
        await model.submit("daft punk")
        await rig.search.onSearch { _ in .failure(.cancelled) }

        try await #require(model.results).refresh()

        #expect(seen.reports.isEmpty)
    }

    @Test("favourites that cannot be read say so on the rows instead of showing none")
    func favouritesUnreadable() async {
        await rig.favorites.failList(with: .offline)
        let rows = feature.makeSearchModel().rows

        await rows.loadFavorites()

        #expect(rows.failure?.hasPrefix("Couldn't load your favourites.") == true)
    }

    @Test("each track save all could not save is reported once as a write")
    func saveAllFailuresReported() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(
            albumTracks: .success(
                HitList(items: [Fixture.track("t1"), Fixture.track("t2"), Fixture.track("t3")])))
        await rig.library.failAdding(titles: ["Song t1", "Song t3"])
        let model = feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()

        await model.saveAll()

        #expect(seen.reports == [.saveAllTrack, .saveAllTrack])
        #expect(Set(seen.reportedAbout) == ["deezer:t1", "deezer:t3"])
    }

    @Test("extras that cannot be read are reported, and the page shows without them")
    func extrasFail() async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        await rig.detail.set(releaseYear: .failure(.offline))
        let model = feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))

        await model.load()

        #expect(seen.reports == [.readYear])
        #expect(seen.reportedAbout == ["deezer:t1"])
        #expect(model.resolution.hit == hit)
        #expect(model.enrichment.enrichment == .none)
    }

    @Test("a page whose content cannot be read again keeps it and reports once")
    func pageRefreshFails() async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        await rig.detail.set(related: .success(HitList(items: [Fixture.track("t2")])))
        let model = feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
        await model.load()
        await rig.detail.set(related: .failure(.offline))

        await model.related.refresh()

        #expect(seen.reports == [.refreshRelated])
        #expect(seen.reportedAbout == ["deezer:t1"])
        #expect(model.related.value?.items.map(\.title) == ["Song t2"])
    }
}
