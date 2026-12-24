import AltuneDownload
import AltuneShared

public struct FrozenTimers: Timers {
    public init() {}

    @MainActor
    public func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        Self.cancelNothing
    }

    @MainActor private static func cancelNothing() {}
}

public struct SilentStreamOpener: StreamOpener {
    public init() {}

    public func open(_ request: StreamRequest) async throws(RequestFailure) -> StreamOpening {
        .open(chunks: AsyncThrowingStream<String, any Error> { _ in })
    }
}

public struct ScriptedAcquisition: AcquisitionPort {
    public let outcome: RetryOutcome
    public let status: StatusOutcome?

    public init(outcome: RetryOutcome, status: StatusOutcome? = nil) {
        self.outcome = outcome
        self.status = status
    }

    public func retry(trackID: String) async -> RetryOutcome {
        outcome
    }

    public func status(trackID: String) async -> StatusOutcome {
        status ?? .reported(ServerStatus(trackID: trackID, status: .pending))
    }
}
