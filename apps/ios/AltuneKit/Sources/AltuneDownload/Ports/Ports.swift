import AltuneShared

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
    func open(_ request: StreamRequest) async throws(RequestFailure) -> StreamOpening
}

public protocol AcquisitionPort: Sendable {
    func retry(trackID: String) async -> RetryOutcome
    func status(trackID: String) async -> StatusOutcome
}
