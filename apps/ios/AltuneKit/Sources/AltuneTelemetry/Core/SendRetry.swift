/// What one send came to. `offline` stops the whole pass; `retry` keeps the event for the next.
public enum SendOutcome: Equatable, Sendable {
    case sent
    case dropped
    case retry
    case offline
}

/// Why a send failed, with the server's own status, so the rule is the web's exactly:
/// `AltuneShared.FailureKind` folds 403 into `unauthorized` and 504 into a timeout, which would
/// change what happens to the event.
public enum SendFailure: Error, Equatable, Sendable {
    case api(status: Int)
    case network
    case other
}

/// Held to `packages/test-cases/telemetry/retry.json`.
public enum SendRetry {
    private static let baseMs = 2_000.0
    private static let capMs = 300_000.0
    private static let maxExponent = 30
    private static let clientErrorFloor = 400
    private static let serverErrorFloor = 500
    private static let keptClientStatuses: Set<Int> = [401, 408, 429]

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
    public static func outcome(of failure: SendFailure) -> SendOutcome {
        switch failure {
        case .network:
            return .offline
        case .other:
            return .retry
        case .api(let status):
            let refused =
                status >= clientErrorFloor && status < serverErrorFloor
                && !keptClientStatuses.contains(status)
            return refused ? .dropped : .retry
        }
    }

    public static func flushAllowed(retryAtMs: Int, nowMs: Int) -> Bool {
        retryAtMs <= nowMs
    }

    private static func pow2(_ exponent: Int) -> Double {
        Double(sign: .plus, exponent: exponent, significand: 1)
    }
}
