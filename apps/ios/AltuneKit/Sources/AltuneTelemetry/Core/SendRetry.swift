public enum SendOutcome: Equatable, Sendable {
    case sent
    case dropped
    case retry
    case offline
}

public enum SendFailure: Error, Equatable, Sendable {
    case api(status: Int)
    case network
    case other
}

public enum SendRetry {
    private static let baseMs = 2_000.0
    private static let capMs = 300_000.0
    private static let maxExponent = 30
    private static let clientErrorFloor = 400
    private static let serverErrorFloor = 500
    private static let keptClientStatuses: Set<Int> = [401, 408, 429]

    public static func backoffMs(failedPasses: Int, random: Double) -> Int {
        let exponent = min(max(failedPasses, 1), maxExponent) - 1
        let ceiling = min(capMs, baseMs * pow2(exponent))
        let half = ceiling / 2
        return Int((half + random * half).rounded())
    }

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
