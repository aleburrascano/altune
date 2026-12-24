import AltuneDownload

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

public struct SilentStreamOpener: StreamOpener {
    public init() {}

    public func open(_ request: StreamRequest) async throws -> StreamOpening {
        .open(chunks: AsyncThrowingStream<String, any Error> { _ in })
    }
}

public struct ScriptedAcquisition: AcquisitionPort {
    public let outcome: RetryOutcome

    public init(outcome: RetryOutcome) {
        self.outcome = outcome
    }

    public func retry(trackID: String) async -> RetryOutcome {
        outcome
    }

    public func status(trackID: String) async -> StatusReport {
        .pending
    }
}
