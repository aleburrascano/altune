public struct SystemTimers: Timers {
    private let sleep: @MainActor @Sendable (_ milliseconds: Int) async throws -> Void

    public init() {
        self.init { try await Task.sleep(for: .milliseconds($0)) }
    }

    package init(
        sleep: @escaping @MainActor @Sendable (_ milliseconds: Int) async throws -> Void
    ) {
        self.sleep = sleep
    }

    @MainActor
    public func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        let sleep = sleep
        let task = Task { @MainActor in
            do {
                try await sleep(milliseconds)
            } catch {
                return
            }
            guard !Task.isCancelled else { return }
            run()
        }
        return { task.cancel() }
    }
}
