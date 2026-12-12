import AltuneShared
import Foundation

public actor ClientErrorReporter {
    private struct Seen {
        let sequence: Int
        let windowStartMs: Int
        let source: ClientErrorSource
        let facts: ErrorFacts
        var suppressed = 0
        var timer: Task<Void, Never>?
    }

    private let clock: any WallClock
    private let monotonic: any MonotonicClock
    private let appVersion: String
    private let enqueue: @Sendable (ClientEvent) async -> Void
    private var seen: [String: Seen] = [:]
    private var sequence = 0

    public init(
        clock: any WallClock,
        monotonic: any MonotonicClock,
        appVersion: String,
        enqueue: @escaping @Sendable (ClientEvent) async -> Void
    ) {
        self.clock = clock
        self.monotonic = monotonic
        self.appVersion = appVersion
        self.enqueue = enqueue
    }

    public func report(_ facts: ErrorFacts, kind: ErrorKind, source: ClientErrorSource) async {
        guard ClientErrors.isReported(source: source, kind: kind) else { return }
        let key = ClientErrors.dedupeKey(source: source, facts: facts)
        let nowMs = nowMs()
        var events: [ClientEvent] = []
        let start = seen[key]?.windowStartMs
        if let start, ClientErrors.isInsideWindow(startMs: start, nowMs: nowMs) {
            countRepeat(key, nowMs: nowMs)
        } else {
            events = open(key, source: source, facts: facts, nowMs: nowMs)
        }
        for event in events { await enqueue(event) }
    }

    public func dispose() {
        for entry in seen.values { entry.timer?.cancel() }
        seen = [:]
    }

    private func open(
        _ key: String, source: ClientErrorSource, facts: ErrorFacts, nowMs: Int
    ) -> [ClientEvent] {
        var events: [ClientEvent] = []
        let previous = seen[key]
        let carried = previous?.suppressed ?? 0
        if let previous { forget(key, previous) }
        events += flushExpired(nowMs: nowMs)
        if previous == nil { events += makeRoom() }
        sequence += 1
        let opened = Seen(sequence: sequence, windowStartMs: nowMs, source: source, facts: facts)
        seen[key] = opened
        events.append(event(opened, suppressed: carried))
        return events
    }

    private func countRepeat(_ key: String, nowMs: Int) {
        guard var entry = seen[key] else { return }
        entry.suppressed += 1
        if entry.timer == nil {
            let remaining = entry.windowStartMs + ClientErrors.dedupeWindowMs - nowMs
            let expected = entry.sequence
            entry.timer = timer(afterMs: remaining) { reporter in
                await reporter.windowEnded(key, sequence: expected)
            }
        }
        seen[key] = entry
    }

    private func windowEnded(_ key: String, sequence expected: Int) async {
        guard !Task.isCancelled, let entry = seen[key], entry.sequence == expected else { return }
        let events = flushRepeats(key, entry)
        for event in events { await enqueue(event) }
    }

    private func flushExpired(nowMs: Int) -> [ClientEvent] {
        let expired = seen.filter {
            !ClientErrors.isInsideWindow(startMs: $0.value.windowStartMs, nowMs: nowMs)
        }
        return expired.sorted { $0.value.sequence < $1.value.sequence }
            .flatMap { flushRepeats($0.key, $0.value) }
    }

    private func makeRoom() -> [ClientEvent] {
        guard seen.count >= ClientErrors.maxTracked else { return [] }
        let quietFirst = seen.sorted {
            let (left, right) = ($0.value, $1.value)
            if (left.suppressed != 0) != (right.suppressed != 0) { return left.suppressed == 0 }
            return left.sequence < right.sequence
        }
        guard let oldest = quietFirst.first else { return [] }
        return flushRepeats(oldest.key, oldest.value)
    }

    private func flushRepeats(_ key: String, _ entry: Seen) -> [ClientEvent] {
        forget(key, entry)
        return entry.suppressed > 0 ? [event(entry, suppressed: entry.suppressed)] : []
    }

    private func forget(_ key: String, _ entry: Seen) {
        entry.timer?.cancel()
        seen[key] = nil
    }

    private func event(_ entry: Seen, suppressed: Int) -> ClientEvent {
        ClientErrors.event(
            source: entry.source, facts: entry.facts, appVersion: appVersion,
            suppressed: suppressed)
    }

    private func timer(
        afterMs: Int,
        then action: @escaping @Sendable (ClientErrorReporter) async -> Void
    ) -> Task<Void, Never> {
        let clock = clock
        let deadline = clock.now().addingTimeInterval(Double(afterMs) / 1_000)
        return Task { [weak self] in
            do {
                try await clock.sleep(until: deadline)
            } catch {
                return
            }
            guard let self else { return }
            await action(self)
        }
    }

    private func nowMs() -> Int {
        monotonic.nowMs()
    }
}
