import AltuneLibrary
import AltuneLibraryTesting
import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class LibraryCaptureTests: CaptureTestCase {
    private func loaded(
        _ services: AppServices,
        chip: LibraryChip = .playlists
    ) async -> LibraryModel {
        let model = services.library.makeLibraryModel()
        model.select(chip)
        await model.loadIfNeeded()
        return model
    }

    private func tab(
        _ services: AppServices,
        model: LibraryModel,
        path: [LibraryRoute] = [],
        confirmingDelete: Bool = false
    ) -> some View {
        LibraryTab(
            feature: services.library, model: model, path: path,
            confirmingDelete: confirmingDelete
        )
        .appEnvironment(services)
    }

    private func readyTrack(in model: LibraryModel) throws -> TrackListModel {
        let tracks = try XCTUnwrap(model.tracks, "the tracks chip has no list")
        XCTAssertTrue(
            tracks.list.items.contains { $0.title == LibraryScreenFixtures.readyTitle },
            "the library has no \(LibraryScreenFixtures.readyTitle)")
        return tracks
    }

    private func roadTrip(in model: LibraryModel) throws -> Playlist {
        let playlists = try XCTUnwrap(model.playlists, "the playlists chip has no list")
        return try XCTUnwrap(
            playlists.items.first { $0.name == LibraryScreenFixtures.playlistName },
            "the library has no playlist named \(LibraryScreenFixtures.playlistName)")
    }

    func testCapturesTheLibraryTabs() async throws {
        for chip in LibraryChip.allCases {
            try await capture("library-\(chip.rawValue)") { _ in
                let services = CaptureFixtures.services()
                let model = await loaded(services, chip: chip)
                return Shot(
                    tab(services, model: model), settling: chip == .tracks ? .moving : .still)
            }
        }
    }

    func testCapturesARefusedRetryInTheTracksList() async throws {
        try await capture("library-retry-refused") { _ in
            let services = CaptureFixtures.services()
            services.downloads.connect()
            let model = await loaded(services, chip: .tracks)
            let tracks = try readyTrack(in: model)
            let failed = try XCTUnwrap(
                tracks.list.items.first { $0.title == LibraryScreenFixtures.failedTitle })

            await tracks.actions.retry(failed)

            let refusal = try XCTUnwrap(tracks.actions.failure, "the refused retry says nothing")
            XCTAssertTrue(refusal.hasPrefix("\(failed.title): "), refusal)
            return Shot(tab(services, model: model), settling: .moving)
        }
    }

    func testCapturesTheSelectionBarAndItsDeleteConfirmation() async throws {
        try await capture("library-selection") { _ in
            let services = CaptureFixtures.services()
            let model = await loaded(services, chip: .tracks)
            let tracks = try readyTrack(in: model)
            tracks.selection.select(all: [try XCTUnwrap(tracks.list.items.first).id])
            return Shot(tab(services, model: model), settling: .moving)
        }
        try await capture("library-delete-confirm") { _ in
            let services = CaptureFixtures.services()
            let model = await loaded(services, chip: .tracks)
            let tracks = try readyTrack(in: model)
            tracks.selection.select(all: [try XCTUnwrap(tracks.list.items.first).id])
            return Shot(tab(services, model: model, confirmingDelete: true), settling: .still)
        }
    }

    func testCapturesAPlaylistAndItsAddTracksSheet() async throws {
        try await capture("library-playlist") { _ in
            let services = CaptureFixtures.services()
            let model = await loaded(services)
            let route = LibraryRoute.playlist(try roadTrip(in: model).id)
            return Shot(tab(services, model: model, path: [route]), settling: .moving)
        }
        try await capture("library-add-tracks") { _ in
            let services = CaptureFixtures.services()
            let model = await loaded(services)
            let page = services.library.makePlaylistDetail(
                id: try roadTrip(in: model).id, playlists: model.playlistsModel)
            await page.loadIfNeeded()
            let sheet = AddTracksSheet(feature: services.library, page: page, onFinished: { _ in })
            return Shot(sheet.appEnvironment(services), settling: .moving)
        }
    }

    func testCapturesTheAddToPlaylistSheetAndTheNameSheet() async throws {
        try await capture("library-add-to-playlist") { _ in
            let services = CaptureFixtures.services()
            let model = await loaded(services, chip: .tracks)
            let tracks = try readyTrack(in: model)
            let sheet = AddToPlaylistSheet(
                playlists: model.playlistsModel,
                trackIDs: [try XCTUnwrap(tracks.list.items.first).id], onFinished: { _ in })
            return Shot(sheet.appEnvironment(services))
        }
        try await capture("library-new-playlist") { _ in
            let services = CaptureFixtures.services()
            let sheet = NameSheet(
                title: "New playlist", initial: "", submitLabel: "Create",
                action: .playlistsCreate, onSubmit: { _ in nil })
            return Shot(sheet.appEnvironment(services))
        }
    }

    func testCapturesAnAlbumPage() async throws {
        try await capture("library-album") { _ in
            let services = CaptureFixtures.services()
            let model = await loaded(services, chip: .albums)
            let albums = try XCTUnwrap(model.albums, "the albums chip has no list")
            let album = try XCTUnwrap(
                albums.items.first { $0.album == LibraryScreenFixtures.albumTitle },
                "the library has no album named \(LibraryScreenFixtures.albumTitle)")
            let route = LibraryRoute.album(GroupTarget(album))
            return Shot(tab(services, model: model, path: [route]), settling: .moving)
        }
    }

    func testCapturesSettingsAndItsActions() async throws {
        try await capture("settings") { _ in
            let services = CaptureFixtures.services()
            return Shot(settings(services, maintenance: services.library.makeMaintenanceModel()))
        }
        try await capture("settings-backfill-done") { _ in
            let services = CaptureFixtures.services()
            let maintenance = services.library.makeMaintenanceModel()
            await maintenance.backfillFeatured()
            let message = try XCTUnwrap(maintenance.backfill.message, "the backfill said nothing")
            XCTAssertTrue(message.contains("Updated 2 of 5 songs."), message)
            return Shot(settings(services, maintenance: maintenance))
        }
        try await capture("settings-clear-confirm") { _ in
            let services = CaptureFixtures.services()
            return Shot(
                settings(
                    services, maintenance: services.library.makeMaintenanceModel(),
                    confirmingClear: true))
        }
    }

    private func settings(
        _ services: AppServices,
        maintenance: MaintenanceModel,
        confirmingClear: Bool = false
    ) -> some View {
        NavigationStack {
            SettingsScreen(
                email: FixtureAuth.email, signOutMessage: nil, maintenance: maintenance,
                dialog: confirmingClear ? .clearHistory : nil, onSignOut: {}
            )
            .shellChrome()
        }
        .appEnvironment(services)
    }
}
