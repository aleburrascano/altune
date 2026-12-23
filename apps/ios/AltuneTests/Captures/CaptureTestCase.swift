import AltuneSearch
import SwiftUI
import UniformTypeIdentifiers
import XCTest

@testable import Altune

struct Shot {
    let view: AnyView
    var settling = Settling.still
    var ready: @MainActor () -> Bool = { true }

    init(
        _ view: some View,
        settling: Settling = .still,
        ready: @escaping @MainActor () -> Bool = { true }
    ) {
        self.view = AnyView(view)
        self.settling = settling
        self.ready = ready
    }
}

@MainActor
class CaptureTestCase: XCTestCase {
    override func setUp() {
        continueAfterFailure = false
    }

    func capture(
        _ screen: String,
        make: @MainActor (Appearance) async throws -> Shot
    ) async throws {
        for appearance in Appearance.allCases {
            let shot = try await make(appearance)
            let png = try await ScreenStage.render(
                shot.view, appearance: appearance, settling: shot.settling, until: shot.ready)
            let attachment = XCTAttachment(data: png, uniformTypeIdentifier: UTType.png.identifier)
            attachment.name = "\(screen)-\(appearance.rawValue)"
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }
}

struct Backdrop<Content: View>: View {
    let content: Content

    @Environment(\.palette) private var palette

    var body: some View {
        ZStack {
            palette.canvas.ignoresSafeArea()
            content
        }
    }
}

@MainActor
enum CaptureFixtures {
    static func services(
        _ fixture: String = AppComposition.signedInFixture,
        playing: Bool = false,
        downloads: String? = nil,
        offline: String? = nil,
        searchLibrary: String? = nil
    ) -> AppServices {
        var environment = [AppComposition.fixtureVariable: fixture]
        if playing { environment[FixturePlayer.variable] = FixturePlayer.playing }
        if let downloads { environment[FixtureDownloads.sceneVariable] = downloads }
        if let offline { environment[FixtureOffline.sceneVariable] = offline }
        if let searchLibrary { environment[FixtureSearch.libraryVariable] = searchLibrary }
        return AppComposition.makeServices(environment: environment)
    }

    static func shell(
        _ services: AppServices,
        tab: AppTab = .discover,
        settling: Settling = .still,
        ready: @escaping @MainActor () -> Bool = { true }
    ) async -> Shot {
        let discover = services.search.makeSearchModel()
        await discover.appear()
        let view = SignedInShell(
            email: FixtureAuth.email,
            signOutMessage: nil,
            search: services.search,
            library: services.library,
            initialTab: tab,
            discover: discover,
            onSignOut: {}
        )
        .appEnvironment(services)
        return Shot(
            view, settling: settling,
            ready: {
                switch discover.recent.list {
                case .start, .entries: return ready()
                case .loading, .failed: return false
                }
            })
    }

    static func isPlaying(_ services: AppServices) -> Bool {
        let snapshot = services.player.snapshot
        return snapshot.phase == .playing && snapshot.positionMs > 0
    }
}
