import AltuneShared
import Foundation

/// The bounded queue of events. It holds at most `OutboxLimits.maxEntries`, sends them in batches
/// sent together, waits `flushDelayMs` after the first event so a burst leaves together, and
/// after a failed pass waits a growing time (`SendRetry.backoffMs`). Every change is saved, so
/// a closed app loses nothing.
actor Outbox {
    private let clock: any WallClock
    private let entropy: any TelemetryEntropy
    private let sender: any EventSender
    private let store: any OutboxStore
    private let log: any TelemetryLog

    private var queue: [OutboxEntry] = []
    private var restored = false
    private var flushing: Task<Void, Never>?
    private var owner: String?
    private var disposed = false
    private var failedPasses = 0
    private var retryAtMs = 0
    private var droppedAtCap = 0
    private var retryTimer: Task<Void, Never>?
    private var delayTimer: Task<Void, Never>?

    init(
        clock: any WallClock,
        entropy: any TelemetryEntropy,
        sender: any EventSender,
        store: any OutboxStore,
        log: any TelemetryLog
    ) {
        self.clock = clock
        self.entropy = entropy
        self.sender = sender
        self.store = store
        self.log = log
    }

    func enqueue(_ event: ClientEvent) async {
        guard !disposed else { return }
        await ensureRestored()
        guard !disposed else { return }
        let now = clock.now()
        let entry = OutboxEntry(
            event: WireEvent.make(
                from: event, eventID: entropy.newID(), occurredAt: Self.iso(now)),
            owner: owner
        )
        let next = capped(OutboxRules.dedupeByID(queue + [entry]))
        queue = next
        if delayTimer == nil && retryTimer == nil {
            delayTimer = timer(afterMs: OutboxLimits.flushDelayMs) { await $0.delayFired() }
        }
        await persist(next)
    }

    /// Sends what is waiting. It returns when the pass is over (not when everything was sent),
    /// and does nothing while a retry wait is running.
    func flush() async {
        await ensureRestored()
        delayTimer?.cancel()
        delayTimer = nil
        if let running = flushing {
            await running.value
            return
        }
        guard !disposed, !queue.isEmpty else { return }
        guard SendRetry.flushAllowed(retryAtMs: retryAtMs, nowMs: nowMs()) else { return }
        let task = Task { await runPass() }
        flushing = task
        await task.value
    }

    func setOwner(_ next: String?) async {
        await ensureRestored()
        owner = next
        let kept = OutboxRules.keep(queue, for: next)
        guard kept.count != queue.count else { return }
        queue = kept
        await persist(kept)
    }

    /// Forgets everything waiting, here and in the store (sign-out).
    func clear() async {
        restored = true
        stopTimers()
        failedPasses = 0
        queue = []
        await persist([])
    }

    func dispose() {
        disposed = true
        stopTimers()
    }

    // MARK: - Passes

    private func runPass() async {
        await pass()
        flushing = nil
    }

    private func pass() async {
        var attempted = Set<String>()
        var retryable = false
        var offline = false
        while !offline && !disposed {
            let batch = OutboxRules.nextBatch(
                queue.filter { OutboxRules.isOwned($0, by: owner) },
                attempted: attempted,
                size: OutboxLimits.batchSize
            )
            if batch.isEmpty { break }
            attempted.formUnion(batch.map(\.event.eventID))
            let outcomes = await sendTogether(batch)
            let done = Set(
                zip(batch, outcomes)
                    .filter { $0.1 == .sent || $0.1 == .dropped }
                    .map(\.0.event.eventID)
            )
            let remaining = queue.filter { !done.contains($0.event.eventID) }
            queue = remaining
            await persist(remaining)
            retryable = retryable || outcomes.contains(.retry) || outcomes.contains(.offline)
            offline = outcomes.contains(.offline)
        }
        guard !disposed else { return }
        if retryable && !queue.isEmpty {
            scheduleRetry()
        } else {
            failedPasses = 0
        }
    }

    private func sendTogether(_ batch: [OutboxEntry]) async -> [SendOutcome] {
        let sender = sender
        let log = log
        return await withTaskGroup(of: (Int, SendOutcome).self) { group in
            for (index, entry) in batch.enumerated() {
                group.addTask {
                    do throws(RequestFailure) {
                        try await sender.send(entry.event)
                        return (index, .sent)
                    } catch {
                        log.warn("[telemetry] sending \(entry.event.type.rawValue) failed")
                        return (index, SendRetry.outcome(of: error))
                    }
                }
            }
            var outcomes = [SendOutcome](repeating: .retry, count: batch.count)
            for await (index, outcome) in group { outcomes[index] = outcome }
            return outcomes
        }
    }

    // MARK: - Timers

    private func scheduleRetry() {
        retryTimer?.cancel()
        failedPasses += 1
        let delay = SendRetry.backoffMs(failedPasses: failedPasses, random: entropy.random())
        retryAtMs = nowMs() + delay
        retryTimer = timer(afterMs: delay) { await $0.retryFired() }
        log.warn("[telemetry] \(queue.count) events queued; retry \(failedPasses) in \(delay)ms")
    }

    private func retryFired() async {
        guard !Task.isCancelled else { return }
        retryTimer = nil
        retryAtMs = 0
        await flush()
    }

    private func delayFired() async {
        guard !Task.isCancelled else { return }
        delayTimer = nil
        await flush()
    }

    private func stopTimers() {
        retryTimer?.cancel()
        delayTimer?.cancel()
        retryTimer = nil
        delayTimer = nil
        retryAtMs = 0
    }

    private func timer(
        afterMs: Int,
        then action: @escaping @Sendable (Outbox) async -> Void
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

    // MARK: - Storage

    /// Merges what the store holds with what arrived before it was read. Nothing is saved until
    /// this has run, so a slow read can never be overwritten by a later change.
    private func ensureRestored() async {
        guard !restored else { return }
        let stored = await loadStored()
        guard !restored else { return }
        restored = true
        queue = capped(OutboxRules.dedupeByID(stored + queue))
    }

    private func loadStored() async -> [OutboxEntry] {
        do {
            return try await store.load()
        } catch {
            log.warn("[telemetry] the stored outbox could not be read; starting empty")
            return []
        }
    }

    private func persist(_ entries: [OutboxEntry]) async {
        do {
            try await store.save(entries)
        } catch {
            log.warn("[telemetry] the outbox could not be saved")
        }
    }

    private func capped(_ entries: [OutboxEntry]) -> [OutboxEntry] {
        let kept = OutboxRules.cap(
            entries,
            max: OutboxLimits.maxEntries,
            maxDiagnostic: OutboxLimits.maxDiagnosticEntries
        )
        let dropped = entries.count - kept.count
        if dropped > 0 {
            droppedAtCap += dropped
            log.warn(
                "[telemetry] dropped \(dropped) outbox entries at the cap (\(droppedAtCap) so far)")
        }
        return kept
    }

    private func nowMs() -> Int {
        Int((clock.now().timeIntervalSince1970 * 1_000).rounded())
    }

    private static func iso(_ date: Date) -> String {
        date.formatted(Date.ISO8601FormatStyle(includingFractionalSeconds: true))
    }
}
