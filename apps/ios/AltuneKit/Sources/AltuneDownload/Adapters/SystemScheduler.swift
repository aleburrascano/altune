import Foundation

/// The real clock: `Task.sleep` on the main actor.
public struct SystemScheduler: Scheduler {
    public init() {}

    @MainActor
    public func after(
        milliseconds: Double,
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
