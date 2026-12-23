import AltuneLibrary
import AltuneOffline
import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class OfflineCaptureTests: CaptureTestCase {
    private func statuses(_ services: AppServices) -> [String: PinStatus] {
        services.offline?.service.entries.mapValues(\.status) ?? [:]
    }

    private func libraryTab(_ services: AppServices, model: LibraryModel) -> some View {
        LibraryTab(feature: services.library, model: model, path: [])
            .offlineAlerts()
            .appEnvironment(services)
    }

    private func tracksModel(_ services: AppServices) async -> LibraryModel {
        let model = services.library.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        return model
    }

    private func settings(_ services: AppServices, confirmingRemove: Bool = false) -> some View {
        NavigationStack {
            SettingsScreen(
                email: FixtureAuth.email, signOutMessage: nil,
                maintenance: services.library.makeMaintenanceModel(),
                dialog: confirmingRemove ? .removeDownloads : nil, onSignOut: {}
            )
            .shellChrome()
        }
        .appEnvironment(services)
    }

    func testCapturesTheSavedDownloadingAndFailedGlyphs() async throws {
        try await capture("offline-library-tracks") { _ in
            let services = CaptureFixtures.services(offline: "mixed")
            let model = await tracksModel(services)
            return Shot(
                libraryTab(services, model: model), settling: .moving,
                ready: { self.statuses(services) == FixtureOffline.mixedStatuses })
        }
    }

    func testCapturesTheSelectionBarWithItsDownloadButton() async throws {
        try await capture("offline-library-selection") { _ in
            let services = CaptureFixtures.services(offline: "empty")
            let model = await tracksModel(services)
            let tracks = try XCTUnwrap(model.tracks, "the tracks chip has no list")
            tracks.selection.select(all: tracks.list.items.map(\.id))
            return Shot(
                libraryTab(services, model: model), settling: .moving,
                ready: { services.offline?.service.isSignedIn == true })
        }
    }

    func testCapturesTheDownloadsCardAndItsRemoveConfirmation() async throws {
        try await capture("offline-settings-saved") { _ in
            let services = CaptureFixtures.services(offline: "saved")
            return Shot(
                settings(services),
                ready: {
                    self.statuses(services) == FixtureOffline.savedStatuses
                        && (services.offline?.bytes ?? 0) > 0
                })
        }
        try await capture("offline-settings-remove-confirm") { _ in
            let services = CaptureFixtures.services(offline: "saved")
            let offline = try XCTUnwrap(services.offline, "the saved scene has no offline service")
            try await savedAll(offline)
            offline.refreshBytes()
            XCTAssertGreaterThan(offline.bytes, 0)
            return Shot(settings(services, confirmingRemove: true))
        }
    }

    private func savedAll(_ offline: OfflineControls) async throws {
        for _ in 0..<200
        where offline.service.entries.mapValues(\.status) != FixtureOffline.savedStatuses {
            try await Task.sleep(for: .milliseconds(50))
        }
        XCTAssertEqual(
            offline.service.entries.mapValues(\.status), FixtureOffline.savedStatuses,
            "the saved scene never finished its downloads")
    }

    func testCapturesTheDownloadsCardWithNothingSaved() async throws {
        try await capture("offline-settings-empty") { _ in
            let services = CaptureFixtures.services(offline: "empty")
            return Shot(
                settings(services),
                ready: { services.offline?.service.isSignedIn == true })
        }
    }

    func testCapturesTheStorageFullAlert() async throws {
        try await capture("offline-storage-full") { _ in
            let services = CaptureFixtures.services(offline: "full")
            let model = await tracksModel(services)
            let offline = try XCTUnwrap(services.offline, "the full scene has no offline service")
            try await signedIn(offline)
            offline.save(["t1"])
            XCTAssertEqual(offline.alert, .storageFull)
            return Shot(
                libraryTab(services, model: model), settling: .moving,
                ready: { offline.alert != nil })
        }
    }

    private func signedIn(_ offline: OfflineControls) async throws {
        for _ in 0..<200 where !offline.service.isSignedIn {
            try await Task.sleep(for: .milliseconds(50))
        }
        XCTAssertTrue(offline.service.isSignedIn, "the fixture never signed in")
    }
}
