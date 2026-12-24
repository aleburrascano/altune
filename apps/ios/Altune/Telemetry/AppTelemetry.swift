import AltuneNetworking
import AltunePlayback
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import Network
import OSLog

@MainActor
final class AppTelemetry {
    private let telemetry: Telemetry?
    private let ownerChanges = SerialWork()
    let recorder: TelemetryRecorder
    let acquisitions: AcquisitionJourneys
    let searchEvents: SearchEvents
    let libraryEvents: LibraryEvents

    private init(telemetry: Telemetry?) {
        self.telemetry = telemetry
        let recorder: TelemetryRecorder
        if let telemetry {
            recorder = TelemetryRecorder(
                telemetry,
                actionEvent: { ClientEvent.buildActionPerformed(action: $0) })
        } else {
            recorder = .silent
        }
        let acquisitions = AcquisitionJourneys(recorder: recorder)
        self.recorder = recorder
        self.acquisitions = acquisitions
        searchEvents = SearchEvents(
            recorder: recorder, acquisitions: acquisitions,
            reportError: { facts, source in
                guard let telemetry else { return }
                Task { await telemetry.reportClientError(facts, source: source) }
            })
        libraryEvents = LibraryEvents(recorder: recorder)
    }

    static func silent() -> AppTelemetry {
        AppTelemetry(telemetry: nil)
    }

    let reachability = NetworkReachability()

    func makeLifecycle(navTaps: NavTaps) -> AppLifecycle? {
        guard let telemetry else { return nil }
        let recorder = recorder
        let reachability = reachability
        return AppLifecycle(
            LifecycleDeps(
                journeys: telemetry.journeys,
                record: { recorder.record($0) },
                store: UserDefaultsLifecycleStore(defaults: .standard),
                clock: SystemMonotonicClock(),
                isOnline: { reachability.isOnline },
                today: { LifecycleClock.today() },
                route: { navTaps.current }))
    }

    func makeListenJourneys() -> ListenJourneys? {
        guard let telemetry else { return nil }
        let recorder = recorder
        let reachability = reachability
        return ListenJourneys(
            ListenJourneyDeps(
                journeys: telemetry.journeys,
                record: { recorder.record($0) },
                isOnline: { reachability.isOnline },
                clock: SystemMonotonicClock()))
    }

    static func live(baseURL: URL, tokens: any AccessTokenSource) -> AppTelemetry {
        let log = OSLogTelemetryLog()
        let store: any OutboxStore =
            (try? FileOutboxStore.inApplicationSupport()) ?? VolatileOutboxStore()
        let telemetry = LiveTelemetry.make(
            serverURL: baseURL,
            transport: AuthTransport.makeTransport(
                timeoutSeconds: AuthTransport.telemetryTimeoutSeconds),
            tokens: tokens,
            appVersion: Self.appVersion,
            host: TelemetryHost(store: store, log: log)
        )
        return AppTelemetry(telemetry: telemetry)
    }

    static var appVersion: String {
        Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String
            ?? "unknown"
    }

    func apply(_ effects: [SessionEffect]) {
        guard let telemetry else { return }
        let steps = effects
        if steps.contains(where: Self.changesOwner) {
            searchEvents.clear()
            acquisitions.clear()
        }
        ownerChanges.enqueue {
            for step in steps {
                switch step {
                case .setOwner(let userID): await telemetry.setOwner(userID)
                case .signOutTelemetry: await telemetry.signOut()
                case .startPlayer, .resetPlayer: break
                }
            }
        }
    }

    func afterOwnerChanges(_ work: @escaping @MainActor @Sendable () -> Void) {
        ownerChanges.enqueue { await MainActor.run(body: work) }
    }

    private static func changesOwner(_ effect: SessionEffect) -> Bool {
        switch effect {
        case .setOwner, .signOutTelemetry: true
        case .startPlayer, .resetPlayer: false
        }
    }

    func reportClientError(_ facts: ErrorFacts, source: ClientErrorSource) {
        guard let telemetry else { return }
        Task { await telemetry.reportClientError(facts, source: source) }
    }

    func flush() {
        guard let telemetry else { return }
        Task { await telemetry.flush() }
    }

    func flushBeforeSuspending(alongside: @escaping @MainActor () async -> Void) {
        let telemetry = telemetry
        let assertion = BackgroundAssertion(name: "altune.background.flush")
        let task = Task {
            async let saved: Void = alongside()
            await telemetry?.flush()
            await saved
            assertion.end()
        }
        assertion.begin { task.cancel() }
    }
}

struct OSLogTelemetryLog: TelemetryLog {
    private let logger = Logger(subsystem: "com.altune.app.native", category: "telemetry")

    func warn(_ message: String) {
        logger.warning("\(message)")
    }
}

actor VolatileOutboxStore: OutboxStore {
    private var held: [OutboxEntry] = []

    func load() async throws(OutboxStoreError) -> [OutboxEntry] {
        held
    }

    func save(_ entries: [OutboxEntry]) async throws(OutboxStoreError) {
        held = entries
    }
}
