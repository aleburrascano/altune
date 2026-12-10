import AltuneDownload

/// A clock that never fires. A fixture state therefore holds for as long as the screen is open,
/// and nothing waits on real time.
public struct FrozenScheduler: Scheduler {
    public init() {}

    @MainActor
    public func after(
        milliseconds: Double,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        Self.cancelNothing
    }

    @MainActor private static func cancelNothing() {}
}

/// A stream that opens and then stays silent, so a fixture never sees a frame it did not script.
public struct SilentStreamOpener: StreamOpener {
    public init() {}

    public func open(_ request: StreamRequest) async throws -> StreamOpening {
        .open(chunks: AsyncThrowingStream<String, any Error> { _ in })
    }
}

/// Answers every retry the same way.
public struct ScriptedAcquisition: AcquisitionPort {
    public let outcome: RetryOutcome

    public init(outcome: RetryOutcome) {
        self.outcome = outcome
    }

    public func retry(trackID: String) async -> RetryOutcome {
        outcome
    }
}
