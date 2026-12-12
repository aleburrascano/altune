import AltuneTelemetry
import Foundation

public final class NavTaps: @unchecked Sendable {
    private struct Pending {
        let route: String
        let journey: Journey<NavTappedStart>
    }

    private let recorder: TelemetryRecorder
    private let lock = NSLock()
    private var pending: Pending?
    private var visited: Set<String> = []
    private var shown = ""

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public var current: String {
        lock.lock()
        defer { lock.unlock() }
        return shown
    }

    public func revisit(_ route: String) -> Bool {
        lock.lock()
        defer { lock.unlock() }
        return visited.contains(route)
    }

    public func started(_ journey: Journey<NavTappedStart>, route: String) {
        lock.lock()
        let alreadyShown = shown == route
        if !alreadyShown { pending = Pending(route: route, journey: journey) }
        lock.unlock()
        if alreadyShown { recorder.record(ClientEvent.endScreenContentVisible(journey: journey)) }
    }

    public func visible(_ route: String) {
        lock.lock()
        if !shown.isEmpty, shown != route { visited.insert(shown) }
        shown = route
        let waiting = pending?.route == route ? pending : nil
        if waiting != nil { pending = nil }
        lock.unlock()
        guard let waiting else { return }
        recorder.record(ClientEvent.endScreenContentVisible(journey: waiting.journey))
    }
}
