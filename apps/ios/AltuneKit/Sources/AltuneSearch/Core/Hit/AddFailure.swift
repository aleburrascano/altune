import AltuneShared

package enum AddFailure: Equatable, Sendable {
    case network
    case server
    case rejected
    case cancelled

    package init(_ failure: RequestFailure) {
        switch failure {
        case .offline, .timedOut, .refused(.timeout):
            self = .network
        case .refused(.rejected), .refused(.conflict), .refused(.rateLimited):
            self = .rejected
        case .cancelled:
            self = .cancelled
        case .refused(.server), .refused(.unauthorized), .refused(.notFound), .refused(.unknown),
            .unreadableReply:
            self = .server
        }
    }
}
