import AltuneTestSupport
import Testing

@MainActor
@discardableResult
func ended<Success: Sendable>(
    _ task: Task<Success, Never>,
    sourceLocation: SourceLocation = #_sourceLocation
) async -> Success? {
    let race = Race<Success>()
    Task { await race.end(.ended(await task.value)) }
    let deadline = Task {
        guard (try? await Task.sleep(for: CallLog<Int>.timeout)) != nil else { return }
        await race.end(.gaveUp)
    }
    defer { deadline.cancel() }
    let outcome = await withTaskCancellationHandler {
        await race.wait()
    } onCancel: {
        Task { await race.end(.cancelled) }
    }
    switch outcome {
    case .ended(let value):
        return value
    case .cancelled:
        return nil
    case .gaveUp:
        Issue.record(
            "gave up waiting for a task to end after \(CallLog<Int>.timeout)",
            sourceLocation: sourceLocation)
        return nil
    }
}

@MainActor
@discardableResult
func ended<Success: Sendable>(
    sourceLocation: SourceLocation = #_sourceLocation,
    _ work: @escaping @MainActor () async -> Success
) async -> Success? {
    await ended(Task { await work() }, sourceLocation: sourceLocation)
}

private enum Outcome<Value: Sendable>: Sendable {
    case ended(Value)
    case cancelled
    case gaveUp
}

private actor Race<Value: Sendable> {
    private var outcome: Outcome<Value>?
    private var waiter: CheckedContinuation<Outcome<Value>, Never>?

    func wait() async -> Outcome<Value> {
        if let outcome { return outcome }
        return await withCheckedContinuation { waiter = $0 }
    }

    func end(_ ended: Outcome<Value>) {
        guard outcome == nil else { return }
        outcome = ended
        waiter?.resume(returning: ended)
        waiter = nil
    }
}
