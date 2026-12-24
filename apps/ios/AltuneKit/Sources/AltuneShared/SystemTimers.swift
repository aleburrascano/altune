public struct SystemTimers: Timers {
    public init() {}

    @MainActor
    public func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        let task = Task { @MainActor in
            do {
                try await Task.sleep(for: .milliseconds(milliseconds))
            } catch {
                return
            }
            run()
        }
        return { task.cancel() }
    }
}
