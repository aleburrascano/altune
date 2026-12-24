public protocol Timers: Sendable {
    @MainActor
    func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void
}
