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
        let hits = try await ScreenFixtures.servers().search.unreleased(
            matching: ScreenFixtures.query)
        let hit = try XCTUnwrap(hits.first { $0.title == ScreenFixtures.unreleasedTitle })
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

    func testCapturesTheUnreleasedPage() async throws {
        try await capture("search-unreleased") { _ in
            let services = CaptureFixtures.services()
            let model = await searched(services)
            let artist = try target(.artist, titled: ScreenFixtures.artistName, in: model)
            return Shot(discover(services, model: model, path: [.unreleased(artist)]))
        }
    }
}
