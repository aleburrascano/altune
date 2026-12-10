import AltuneShared

/// Saves the queue to the server soon after it changes, and never twice in a row with the same
/// content. Asking again while a save runs makes one more save after it, so the last change is
/// never lost. A failed save is remembered and tried again on the next change.
@MainActor
final class QueueSaver {
    static let delayMs = 1_500

    var provider: @MainActor () -> QueueToSave? = { nil }
    var onResult: @MainActor (RequestFailure?) -> Void = { _ in }

    private let server: any QueueStateServer
    private let timers: any Timers
    private var cancelTimer: (@MainActor () -> Void)?
    private var running = false
    private var again = false
    private var lastSaved: QueueToSave?
    private var generation = 0
    private var task: Task<Void, Never>?

    init(server: any QueueStateServer, timers: any Timers) {
        self.server = server
        self.timers = timers
    }

    /// Saves after a short delay; a request while one is waiting joins it.
    func request() {
        guard cancelTimer == nil else { return }
        cancelTimer = timers.after(milliseconds: Self.delayMs) { [weak self] in
            self?.flush()
        }
    }

    func flush() {
        stopTimer()
        guard !running else {
            again = true
            return
        }
        running = true
        let owned = generation
        task = Task { [weak self] in
            await self?.drain(owned: owned)
        }
    }

    /// Saves now and returns when the save, and any save it made necessary, has finished.
    func flushAndWait() async {
        flush()
        await task?.value
    }

    /// Forgets what was saved and abandons a save in flight: the queue belongs to someone else.
    func dispose() {
        stopTimer()
        generation += 1
        task?.cancel()
        task = nil
        running = false
        again = false
        lastSaved = nil
    }

    private func stopTimer() {
        cancelTimer?()
        cancelTimer = nil
    }

    private func drain(owned: Int) async {
        repeat {
            again = false
            await saveOnce(owned: owned)
            guard owned == generation else { return }
        } while again
        running = false
    }

    private func saveOnce(owned: Int) async {
        guard let queue = provider(), queue != lastSaved else { return }
        do throws(RequestFailure) {
            try await server.save(queue)
        } catch {
            if owned == generation, error != .cancelled { onResult(error) }
            return
        }
        guard owned == generation else { return }
        lastSaved = queue
        onResult(nil)
    }
}
