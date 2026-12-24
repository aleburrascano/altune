import AltuneShared
import Testing

@MainActor
final class ManualScheduler: Timers {
    private struct Job {
        let id: Int
        let due: Int
        let run: @MainActor () -> Void
    }

    private var now = 0
    private var nextID = 0
    private var jobs: [Job] = []
    private(set) var delays: [Int] = []

    var pending: Int {
        jobs.count
    }

    func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        nextID += 1
        let id = nextID
        delays.append(milliseconds)
        jobs.append(Job(id: id, due: now + milliseconds, run: run))
        return { [weak self] in self?.jobs.removeAll { $0.id == id } }
    }

    func advance(_ milliseconds: Int) {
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
