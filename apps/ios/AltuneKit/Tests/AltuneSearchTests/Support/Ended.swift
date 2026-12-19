@MainActor
@discardableResult
func ended<Success: Sendable>(_ task: Task<Success, Never>) async -> Success? {
    let race = Race<Success>()
    Task { await race.end(await task.value) }
    return await withTaskCancellationHandler {
        await race.wait()
    } onCancel: {
        Task { await race.end(nil) }
    }
}

@MainActor
@discardableResult
func ended<Success: Sendable>(
    _ work: @escaping @MainActor () async -> Success
) async -> Success? {
    await ended(Task { await work() })
}

private actor Race<Value: Sendable> {
    private var isOver = false
    private var result: Value?
    private var waiter: CheckedContinuation<Value?, Never>?

    func wait() async -> Value? {
        guard !isOver else { return result }
        return await withCheckedContinuation { waiter = $0 }
    }

    func end(_ value: Value?) {
        guard !isOver else { return }
        isOver = true
        result = value
        waiter?.resume(returning: value)
        waiter = nil
    }
}
