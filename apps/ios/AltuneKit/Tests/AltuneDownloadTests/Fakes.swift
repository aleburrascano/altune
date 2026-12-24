import AltuneDownload
import Foundation
import Testing

@MainActor
final class ManualScheduler: Scheduler {
    private struct Job {
        let id: Int
        let due: Double
        let run: @MainActor () -> Void
    }

    private var now = 0.0
    private var nextID = 0
    private var jobs: [Job] = []
    private(set) var delays: [Double] = []

    var pending: Int {
        jobs.count
    }

    func after(
        milliseconds: Double,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        nextID += 1
        let id = nextID
        delays.append(milliseconds)
        jobs.append(Job(id: id, due: now + milliseconds, run: run))
        return { [weak self] in self?.jobs.removeAll { $0.id == id } }
    }

    func advance(_ milliseconds: Double) {
        let target = now + milliseconds
        while let job = jobs.filter({ $0.due <= target }).min(by: { $0.due < $1.due }) {
            jobs.removeAll { $0.id == job.id }
            now = max(now, job.due)
            job.run()
        }
        now = target
    }
}

@MainActor
func eventually(
    _ message: Comment = "the condition never held",
    sourceLocation: SourceLocation = #_sourceLocation,
    _ condition: @MainActor () -> Bool
) async {
    for _ in 0..<5_000 {
        if condition() { return }
        await Task.yield()
    }
    Issue.record(message, sourceLocation: sourceLocation)
}

@MainActor
final class FakeOpener: StreamOpener {
    enum Step {
        case live
        case refused(status: Int, retryAfter: String?)
    }

    private var steps: [Step]
    private(set) var requests: [StreamRequest] = []
    private(set) var streams: [AsyncThrowingStream<String, any Error>.Continuation] = []

    init(_ steps: Step...) {
        self.steps = steps
    }

    func open(_ request: StreamRequest) async throws -> StreamOpening {
        requests.append(request)
        let step = steps.isEmpty ? Step.live : steps.removeFirst()
        switch step {
        case .refused(let status, let retryAfter):
            return .refused(status: status, retryAfter: retryAfter)
        case .live:
            let (stream, continuation) = AsyncThrowingStream<String, any Error>.makeStream()
            streams.append(continuation)
            return .open(chunks: stream)
        }
    }

    func push(_ text: String, to index: Int = 0) {
        streams[index].yield(text)
    }

    func end(_ index: Int = 0) {
        streams[index].finish()
    }
}

@MainActor
final class FakeAcquisition: AcquisitionPort {
    private(set) var calls: [String] = []
    private var waiting: [CheckedContinuation<RetryOutcome, Never>] = []

    func retry(trackID: String) async -> RetryOutcome {
        calls.append(trackID)
        return await withCheckedContinuation { waiting.append($0) }
    }

    var reported: StatusReport = .unknown
    private(set) var statusCalls: [String] = []

    func status(trackID: String) async -> StatusReport {
        statusCalls.append(trackID)
        return reported
    }

    var isWaiting: Bool {
        !waiting.isEmpty
    }

    func answer(_ outcome: RetryOutcome) {
        waiting.removeFirst().resume(returning: outcome)
    }
}

extension DownloadsStore {
    func shown(_ trackID: TrackID) -> ShownDownload? {
        state.items.first { $0.trackID == trackID }
    }
}

func frameText(id: String, event: String, json: String) -> String {
    "id: \(id)\nevent: \(event)\ndata: \(json)\n\n"
}

final class Recorder<Value: Sendable>: @unchecked Sendable {
    private let lock = NSLock()
    private var stored: [Value] = []

    var values: [Value] {
        lock.withLock { stored }
    }

    func add(_ value: Value) {
        lock.withLock { stored.append(value) }
    }
}
