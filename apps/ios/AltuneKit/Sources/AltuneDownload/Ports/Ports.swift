import Foundation

public struct StreamRequest: Equatable, Sendable {
    public let lastEventID: String

    public init(lastEventID: String) {
        self.lastEventID = lastEventID
    }
}

public enum StreamOpening: Sendable {
    case open(chunks: AsyncThrowingStream<String, any Error>)
    case refused(status: Int, retryAfter: String?)
}

public protocol StreamOpener: Sendable {
    func open(_ request: StreamRequest) async throws -> StreamOpening
}

public protocol AcquisitionPort: Sendable {
    func retry(trackID: String) async -> RetryOutcome
    func status(trackID: String) async -> StatusOutcome
}

public protocol Scheduler: Sendable {
    @MainActor
    func after(
        milliseconds: Double,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void
}
