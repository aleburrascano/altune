import AltuneAuth
import AltuneDownload
import AltuneLibrary
import AltuneNetworking
import AltunePlayback
import AltunePlayerWiring
import AltuneSearch
import AltuneShared
import AltuneTelemetry
import Foundation
import SwiftUI

struct AppServices {
    let authModel: AuthModel
    let search: SearchFeature
    let downloads: DownloadsService
    let libraryInvalidator: LibraryInvalidator
    let library: LibraryFeature
    let appearance: AppearanceModel
    let player: PlayerController
    let lyrics: LyricsModel
    let presentation: PlayerPresentation
    let telemetry: AppTelemetry
    let session: SessionCoordinator?
    let nowPlaying: NowPlayingCenter?
    let offline: OfflineControls?
    let offlineSession: OfflineSession?
    let navTaps: NavTaps
    let lifecycle: AppLifecycle?
}

enum LaunchMode: Equatable {
    case live
    case fixture(signedIn: Bool)
}

enum AppComposition {
    static let fixtureVariable = "ALTUNE_UI_FIXTURE"
    static let signedInFixture = "signed-in"
    static let signedOutFixture = "signed-out"

    static func launchMode(environment: [String: String]) -> LaunchMode {
        switch environment[fixtureVariable] {
        case nil:
            return .live
        case signedInFixture:
            return .fixture(signedIn: true)
        case signedOutFixture:
            return .fixture(signedIn: false)
        case let other?:
            fatalError(
                "\(fixtureVariable) is \(other); it must be \(signedInFixture) or \(signedOutFixture)"
            )
        }
    }

    static let appearanceVariable = "ALTUNE_UI_APPEARANCE"

    static func colorScheme(environment: [String: String]) -> ColorScheme? {
        #if DEBUG
            switch environment[appearanceVariable] {
            case "light": return .light
            case "dark": return .dark
            default: return nil
            }
        #else
            return nil
        #endif
    }

    @MainActor
    static func makeAuthModel(environment: [String: String]) -> AuthModel {
        makeServices(environment: environment).authModel
    }

    @MainActor
    static func makeServices(environment: [String: String]) -> AppServices {
        #if DEBUG
            if case .fixture(let signedIn) = launchMode(environment: environment) {
                let invalidator = LibraryInvalidator()
                let (player, lyrics) = FixturePlayer.make(environment: environment)
                let downloads = FixtureDownloads.makeService(
                    environment: environment, invalidator: invalidator)
                return AppServices(
                    authModel: FixtureAuth.makeModel(signedIn: signedIn),
                    search: FixtureSearch.makeFeature(
                        playback: SearchPlayback(player: player),
                        downloads: SearchRetries(downloads: downloads), environment: environment),
                    downloads: downloads,
                    libraryInvalidator: invalidator,
                    library: FixtureLibrary.makeFeature(
                        playback: LibraryPlayer(player: player),
                        downloads: LibraryRetries(downloads: downloads)),
                    appearance: FixtureLibrary.makeAppearance(),
                    player: player,
                    lyrics: lyrics,
                    presentation: PlayerPresentation(),
                    telemetry: .silent(),
                    session: nil,
                    nowPlaying: nil,
                    offline: FixtureOffline.makeControls(environment: environment),
                    offlineSession: nil,
                    navTaps: NavTaps(recorder: .silent),
                    lifecycle: nil
                )
            }
        #endif
        return makeLiveServices(environment: environment)
    }

    @MainActor
    private static func makeLiveServices(environment: [String: String]) -> AppServices {
        let baseURL = AppConfig.apiBaseURL(environment: environment)
        let transport = AuthTransport.makeTransport()
        let clock = SystemWallClock()
        let accountEvents = AccountEventRelay()
        let service = makeAuthService(
            baseURL: baseURL, transport: transport, clock: clock, accountEvents: accountEvents)
        let invalidator = LibraryInvalidator()
        let authModel = AuthModel(service: service, clock: clock)
        let telemetry = AppTelemetry.live(baseURL: baseURL, tokens: service)
        bindAccountEvents(accountEvents, recorder: telemetry.recorder)
        let servers = LivePlayback.servers(
            serverURL: baseURL, transport: transport, tokens: service,
            playStarts: TelemetryPlayStartSink(recorder: telemetry.recorder))
        let offline = OfflineComposition.live(
            urls: servers.urls, clock: clock, timers: SystemTimers(),
            telemetry: telemetry.recorder, authModel: authModel)
        let playback = makePlayback(
            servers: servers, clock: clock, authModel: authModel,
            localAudio: offline?.controls.service)
        let player = playback.makePlayer(engine: AVPlayerEngine())
        let navTaps = NavTaps(recorder: telemetry.recorder)
        bindPlayerTelemetry(player: player, telemetry: telemetry, authModel: authModel)
        let downloads = DownloadsComposition.live(
            LiveDownloads.Server(url: baseURL, transport: transport, tokens: service),
            clock: clock,
            hooks: downloadHooks(invalidator, offline?.session, telemetry.acquisitions))
        return AppServices(
            authModel: authModel,
            search: makeSearch(
                LiveSearch.servers(serverURL: baseURL, transport: transport, tokens: service),
                player: player, downloads: downloads, clock: clock, telemetry: telemetry),
            downloads: downloads,
            libraryInvalidator: invalidator,
            library: LiveLibrary.feature(
                serverURL: baseURL, transport: transport, tokens: service,
                downloads: LibraryRetries(downloads: downloads), clock: clock,
                playback: LibraryPlayer(player: player),
                signals: telemetry.libraryEvents.signals),
            appearance: AppearanceModel(store: UserDefaultsAppearanceStore(defaults: .standard)),
            player: player,
            lyrics: playback.makeLyricsModel(),
            presentation: PlayerPresentation(),
            telemetry: telemetry,
            session: SessionCoordinator(player: player, telemetry: telemetry),
            nowPlaying: NowPlayingCenter(player: player),
            offline: offline?.controls,
            offlineSession: offline?.session,
            navTaps: navTaps,
            lifecycle: telemetry.makeLifecycle(navTaps: navTaps)
        )
    }

    @MainActor
    private static func makeSearch(
        _ servers: SearchServers,
        player: PlayerController,
        downloads: DownloadsService,
        clock: SystemWallClock,
        telemetry: AppTelemetry
    ) -> SearchFeature {
        SearchFeature(
            servers: servers,
            device: SearchDevice(
                playback: SearchPlayback(player: player),
                downloads: SearchRetries(downloads: downloads), clock: clock),
            reporting: SearchReporting(signals: telemetry.searchEvents.signals))
    }

    @MainActor
    private static func bindAccountEvents(
        _ accountEvents: AccountEventRelay, recorder: TelemetryRecorder
    ) {
        accountEvents.bind(
            { recorder.record($0) }, flush: { await recorder.flush() },
            owner: { recorder.setOwner($0) })
    }

    private static func makeAuthService(
        baseURL: URL,
        transport: CorrelatedTransport,
        clock: SystemWallClock,
        accountEvents: AccountEventRelay
    ) -> AuthService {
        AuthService(
            server: OpenAPIAuthServer(serverURL: baseURL, transport: transport),
            store: KeychainSessionStore(),
            clock: clock,
            verifiers: KeychainVerifierStore(),
            linkHost: AppConfig.authLinkHost,
            telemetry: AccountTelemetry(relay: accountEvents)
        )
    }

    @MainActor
    private static func downloadHooks(
        _ invalidator: LibraryInvalidator,
        _ offline: OfflineSession?,
        _ acquisitions: AcquisitionJourneys
    ) -> DownloadHooks {
        DownloadHooks(
            onLibraryChanged: { invalidator.invalidate() },
            onAudioReplaced: { offline?.audioReplaced(trackID: $0.value) },
            reporting: DownloadReporting(
                onStateChanged: { acquisitions.stateChanged($0) },
                onEnding: { acquisitions.ending($0) }))
    }

    @MainActor
    private static func bindPlayerTelemetry(
        player: PlayerController, telemetry: AppTelemetry, authModel: AuthModel
    ) {
        let recorder = telemetry.recorder
        if let listening = telemetry.makeListenJourneys() {
            player.observe { listening.observe($0) }
        }
        player.onRestored = { restored in
            guard let opened = authModel.openedForQueue, case .signedIn(let user) = authModel.phase
            else { return }
            ListenJourneys.recordQueueRestored(
                restored, opened: opened, owner: user.id, on: recorder)
        }
        PlayerTelemetry.bindListenSignals(player: player, recorder: recorder)
        PlayerTelemetry.bindFailures(player: player) { facts in
            Task { @MainActor in telemetry.reportClientError(facts, source: .playback) }
        }
    }

    @MainActor
    private static func makePlayback(
        servers: PlaybackServers,
        clock: SystemWallClock,
        authModel: AuthModel,
        localAudio: (any LocalAudioSource)?
    ) -> PlaybackFeature {
        let monotonic = SystemMonotonicClock()
        return PlaybackFeature(
            servers: servers,
            wallClock: clock,
            clock: monotonic,
            timers: SystemTimers(),
            probes: PlayProbes(
                launchedAtMs: monotonic.nowMs(),
                isSessionRenewing: { authModel.phase == .restoring }),
            newSeed: { UInt32.random(in: .min ... .max) },
            localAudio: localAudio
        )
    }

    static let launchLinkVariable = "ALTUNE_UI_OPEN_URL"

    static func launchLink(environment: [String: String]) -> URL? {
        #if DEBUG
            return environment[launchLinkVariable].flatMap { URL(string: $0) }
        #else
            return nil
        #endif
    }
}
