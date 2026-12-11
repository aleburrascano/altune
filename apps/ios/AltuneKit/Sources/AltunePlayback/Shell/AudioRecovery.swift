import AltuneShared

@MainActor
public final class AudioRecovery {
    public enum Outcome: Equatable, Sendable {
        case requested
        case skipped
        case failed(RequestFailure)
    }

    private let server: any AudioRecoveryServer
    private let clock: any MonotonicClock
    private var budget = RecoveryBudget()

    public init(server: any AudioRecoveryServer, clock: any MonotonicClock) {
        self.server = server
        self.clock = clock
    }

    public func recover(trackID: String) async -> Outcome {
        guard budget.claim(trackID: trackID, nowMs: clock.nowMs()) else { return .skipped }
        do throws(RequestFailure) {
            try await server.recover(trackID: trackID)
            return .requested
        } catch {
            return .failed(error)
        }
    }

    public func reset() {
        budget.reset()
    }
}
