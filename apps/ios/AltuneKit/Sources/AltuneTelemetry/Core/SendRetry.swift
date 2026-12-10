import AltuneShared

/// What one send came to. `offline` stops the whole pass; `retry` keeps the event for the next.
public enum SendOutcome: Equatable, Sendable {
    case sent
    case dropped
    case retry
    case offline
}

/// Held to `packages/test-cases/telemetry/retry.json`.
public enum SendRetry {
    private static let baseMs = 2_000.0
    private static let capMs = 300_000.0
    private static let maxExponent = 30

    /// One to two seconds after the first failed pass, doubling to at most 5 minutes, with the
    /// upper half of each wait chosen by `random` (0 to 1).
    public static func backoffMs(failedPasses: Int, random: Double) -> Int {
        let exponent = min(max(failedPasses, 1), maxExponent) - 1
        let ceiling = min(capMs, baseMs * pow2(exponent))
        let half = ceiling / 2
        return Int((half + random * half).rounded())
    }

    /// A refusal the server will never take (a 4xx other than 401, 408 and 429) is dropped, no
    /// connection stops the pass, anything else is kept for a retry.
    ///
    /// `FailureKind` folds 403 into `unauthorized`, so a 403 is kept; the server does not send it
    /// for events.
    public static func outcome(of failure: RequestFailure) -> SendOutcome {
        switch failure {
        case .offline, .timedOut:
            return .offline
        case .unreadableReply, .cancelled:
            return .retry
        case .refused(let kind):
            switch kind {
            case .notFound, .conflict, .rejected:
                return .dropped
            case .unauthorized, .timeout, .rateLimited, .server, .unknown:
                return .retry
            }
        }
    }

    public static func flushAllowed(retryAtMs: Int, nowMs: Int) -> Bool {
        retryAtMs <= nowMs
    }

    private static func pow2(_ exponent: Int) -> Double {
        Double(sign: .plus, exponent: exponent, significand: 1)
    }
}
