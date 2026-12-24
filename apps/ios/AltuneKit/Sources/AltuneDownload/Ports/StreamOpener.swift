import AltuneShared

package struct StreamRequest: Equatable, Sendable {
    package let lastEventID: EventID

    package init(lastEventID: EventID) {
        self.lastEventID = lastEventID
    }
}

package enum StreamOpening: Sendable {
    case open(chunks: AsyncThrowingStream<String, any Error>)
    case refused(status: Int, retryAfter: String?)
}

package protocol StreamOpener: Sendable {
    func open(_ request: StreamRequest) async throws(RequestFailure) -> StreamOpening
}
