import AltuneLibrary
import AltuneLibraryTesting
import AltuneSearch
import AltuneSearchTesting
import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class SearchCaptureTests: CaptureTestCase {
    private func searched(_ services: AppServices) async -> SearchModel {
        let model = services.search.makeSearchModel()
        await model.submit(ScreenFixtures.query)
        return model
    }

    private func target(
        _ kind: HitKind,
        titled title: String,
        in model: SearchModel
    ) throws -> DetailTarget {
        let results = try XCTUnwrap(model.results, "searching found no results")
        let hit = try XCTUnwrap(
            results.firstPage?.results.first { $0.kind == kind && $0.title == title },
            "no \(kind) named \(title) in the results")
        return try XCTUnwrap(DetailTarget(hit: hit), "\(title) cannot be opened")
    }

    private func discover(
        _ services: AppServices,
        model: SearchModel,
        path: [SearchRoute] = []
    ) -> some View {
        DiscoverTab(
            feature: services.search, library: services.library, model: model,
            path: .constant(path)
        )
        .appEnvironment(services)
    }

    private func albumLibrary(_ services: AppServices) async throws -> LibraryTracks {
        let model = await searched(services)
        let album = try target(.album, titled: ScreenFixtures.albumTitle, in: model)
        let page = services.search.makeAlbumDetail(album)
        await page.load()
        page.stopPolling()
        return try XCTUnwrap(page.library.tracks, "the album page has no library section")
    }

    private func shownRows(
        of library: LibraryTracks
    ) throws -> (rows: [LibraryRowValue], end: LibraryListEnd) {
        guard case .rows(_, let rows, let end) = library.view else {
            throw StageFailure(description: "the library section shows no rows")
        }
        return (rows, end)
    }

    private func librarySection(
        _ library: LibraryTracks,
        _ services: AppServices
    ) -> some View {
        DetailPage { LibraryTracksSection(library: library) }
            .defaultScrollAnchor(.bottom)
            .appEnvironment(services)
    }

    func testCapturesTheAlbumLibraryShowingItsNextPageOnceItsLastRowAppears() async throws {
        try await capture("search-album-library-next-page") { _ in
            let services = CaptureFixtures.services(
                searchLibrary: ScreenFixtures.LibraryScene.paged.rawValue)
            let library = try await albumLibrary(services)
            let first = try shownRows(of: library).rows
            XCTAssertEqual(first.count, 100, "the first page is not 100 rows")

            await library.rowAppeared(try XCTUnwrap(first.last).id)

            let shown = try shownRows(of: library)
            XCTAssertEqual(shown.rows.count, 150, "the next page's rows are not shown")
            XCTAssertEqual(shown.rows.last?.title, "Song 150")
            XCTAssertEqual(shown.end, .nothing)
            return Shot(librarySection(library, services))
        }
    }

    func testCapturesTheAlbumLibraryEndingInARetryRowWhenItsNextPageFails() async throws {
        try await capture("search-album-library-retry") { _ in
            let services = CaptureFixtures.services(
                searchLibrary: ScreenFixtures.LibraryScene.nextPageFails.rawValue)
            let library = try await albumLibrary(services)
            let first = try shownRows(of: library).rows

            await library.rowAppeared(try XCTUnwrap(first.last).id)

            let shown = try shownRows(of: library)
            XCTAssertEqual(shown.rows.count, 100, "a failed page dropped the shown rows")
            XCTAssertEqual(
                shown.end, .retry("Couldn't load more. You seem to be offline. Try again."))
            return Shot(librarySection(library, services))
        }
    }

    func testCapturesTheFeaturingPage() async throws {
        try await capture("featuring") { _ in
            let services = CaptureFixtures.services()
            let model = await searched(services)
            let guest = FeaturedArtist(name: LibraryScreenFixtures.featuredName)
            return Shot(
                discover(services, model: model, path: [.featuring(guest)]), settling: .moving)
        }
    }

    func testCapturesTheSearchResults() async throws {
        try await capture("search-results") { _ in
            let services = CaptureFixtures.services()
            let model = await searched(services)
            return Shot(discover(services, model: model), settling: .moving)
        }
    }

    func testCapturesTheVersionsOfAnUnreleasedTrack() async throws {
        let hit = try XCTUnwrap(
            ScreenFixtures.unreleased.first { $0.title == ScreenFixtures.unreleasedTitle })
        try await capture("search-versions") { _ in
            let services = CaptureFixtures.services()
            return Shot(VersionsSheet(row: UnreleasedRowValue(hit)).appEnvironment(services))
        }
    }

    func testCapturesTheAlbumPage() async throws {
        try await capture("search-album") { _ in
            let services = CaptureFixtures.services()
            let model = await searched(services)
            let album = try target(.album, titled: ScreenFixtures.albumTitle, in: model)
            return Shot(
                discover(services, model: model, path: [SearchRoute(album)]), settling: .moving)
        }
    }

    func testCapturesTheTrackPage() async throws {
        try await capture("search-track") { _ in
            let services = CaptureFixtures.services()
            let model = await searched(services)
            let track = try target(.track, titled: ScreenFixtures.trackTitle, in: model)
            return Shot(
                discover(services, model: model, path: [SearchRoute(track)]), settling: .moving)
        }
    }

    func testCapturesTheArtistPageWithTheServersSections() async throws {
        try await capture("search-artist") { _ in
            let services = CaptureFixtures.services()
            let model = await searched(services)
            let artist = try target(.artist, titled: ScreenFixtures.artistName, in: model)
            return Shot(
                discover(services, model: model, path: [SearchRoute(artist)]), settling: .moving)
        }
    }

    func testCapturesTheUnreleasedPage() async throws {
        try await capture("search-unreleased") { _ in
            let services = CaptureFixtures.services()
            let model = await searched(services)
            let artist = try target(.artist, titled: ScreenFixtures.artistName, in: model)
            return Shot(discover(services, model: model, path: [.unreleased(artist)]))
        }
    }
}
