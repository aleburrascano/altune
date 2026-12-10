import AltuneShared
import Foundation
import OpenAPIRuntime

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

extension RequestFailure {
    private static let gatewayTimeoutStatus = 504

    /// What a call through the generated client threw, in words a screen can show.
    public init(from error: any Error) {
        if error is CancellationError {
            self = .cancelled
            return
        }
        if let clientError = error as? ClientError {
            self = Self.failure(of: clientError.underlyingError)
        } else {
            self = Self.failure(of: error)
        }
    }

    private static func failure(of cause: any Error) -> RequestFailure {
        switch cause {
        case is CancellationError:
            return .cancelled
        case let refusal as RefusedByServer:
            return refusal.status == gatewayTimeoutStatus
                ? .timedOut : .refused(FailureKind(status: refusal.status))
        case let network as URLError:
            switch network.code {
            case .cancelled:
                return .cancelled
            case .timedOut:
                return .timedOut
            default:
                return .offline
            }
        default:
            return .unreadableReply
        }
    }
}
