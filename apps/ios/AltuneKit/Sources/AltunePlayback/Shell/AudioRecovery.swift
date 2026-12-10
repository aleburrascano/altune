import AltuneShared

/// Asks the server to repair a track's audio after the track failed to play, within the
/// recovery budget, so a track that never plays cannot flood the server.
@MainActor
public final class AudioRecovery {
    public enum Outcome: Equatable, Sendable {
        case requested
        /// The budget said not yet; nothing was sent.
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

    /// Forgets every attempt: a new person signed in.
    public func reset() {
        budget.reset()
    }
}
