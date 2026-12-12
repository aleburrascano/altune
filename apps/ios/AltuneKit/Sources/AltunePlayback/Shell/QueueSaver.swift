import AltuneShared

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

    func flushAndWait() async {
        flush()
        await task?.value
    }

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
            if let position = queue.positionUpdate(since: lastSaved) {
                try await server.savePosition(position)
            } else {
                try await server.save(queue)
            }
        } catch {
            if owned == generation, error != .cancelled { onResult(error) }
            return
        }
        guard owned == generation else { return }
        lastSaved = queue
        onResult(nil)
    }
}
