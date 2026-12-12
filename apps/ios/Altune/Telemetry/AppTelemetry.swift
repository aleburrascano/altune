import AltuneNetworking
import AltunePlayback
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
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
        searchEvents = SearchEvents(recorder: recorder, acquisitions: acquisitions)
        libraryEvents = LibraryEvents(recorder: recorder)
    }

    static func silent() -> AppTelemetry {
        AppTelemetry(telemetry: nil)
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
