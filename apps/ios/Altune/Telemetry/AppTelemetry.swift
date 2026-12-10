import AltuneNetworking
import AltunePlayback
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import OSLog

/// What the app holds of telemetry: the recorder the screens use, and the few moments the app
/// itself reports (who is signed in, the scene going to the background). Nothing here throws:
/// telemetry that cannot send queues and carries on.
@MainActor
final class AppTelemetry {
    private let telemetry: Telemetry?
    /// Who is signed in changes the outbox; the changes must happen in the order they came.
    private let ownerChanges = SerialWork()
    let recorder: TelemetryRecorder

    private init(telemetry: Telemetry?) {
        self.telemetry = telemetry
        if let telemetry {
            recorder = TelemetryRecorder(telemetry)
        } else {
            recorder = .silent
        }
    }

    /// Sends nothing: the screen captures and previews.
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

    /// The telemetry steps of a change of who is signed in, in order.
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

    /// The scene is active again.
    func flush() {
        guard let telemetry else { return }
        Task { await telemetry.flush() }
    }

    /// The scene is going to the background: the send runs inside a background-task assertion, so
    /// it can finish after the app is no longer in front. Each send gives up after
    /// `AuthTransport.telemetryTimeoutSeconds`, and the assertion ends when iOS says time is up.
    /// `alongside` runs inside the same assertion (the saved queue), so neither is cut short.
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

/// Holds events until the app closes, when the file in Application Support cannot be had.
actor VolatileOutboxStore: OutboxStore {
    private var held: [OutboxEntry] = []

    func load() async throws(OutboxStoreError) -> [OutboxEntry] {
        held
    }

    func save(_ entries: [OutboxEntry]) async throws(OutboxStoreError) {
        held = entries
    }
}
