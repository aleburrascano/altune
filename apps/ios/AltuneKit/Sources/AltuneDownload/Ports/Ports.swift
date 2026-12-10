import Foundation

public struct StreamRequest: Equatable, Sendable {
    /// The id of the last frame seen, sent as `Last-Event-ID`; empty on the first connection.
    public let lastEventID: String

    public init(lastEventID: String) {
        self.lastEventID = lastEventID
    }
}

public enum StreamOpening: Sendable {
    /// The stream is open. `chunks` is the body as text; it must end, or throw, when the task
    /// that reads it is cancelled.
    case open(chunks: AsyncThrowingStream<String, any Error>)
    /// The server refused: its status, and its `Retry-After` header when it sent one.
    case refused(status: Int, retryAfter: String?)
}

/// Opens `GET /v1/events`. `open` must also stop, by throwing, when its calling task is cancelled.
public protocol StreamOpener: Sendable {
    func open(_ request: StreamRequest) async throws -> StreamOpening
}

/// `POST /v1/tracks/{trackId}/retry`. A refusal is an outcome, not an error.
public protocol AcquisitionPort: Sendable {
    func retry(trackID: String) async -> RetryOutcome
}

/// Runs a closure once after a delay, on the main actor. Cancelling a run that has already
/// happened does nothing.
public protocol Scheduler: Sendable {
    @MainActor
    func after(
        milliseconds: Double,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void
}
