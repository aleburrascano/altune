import Foundation

public struct PlayOutcome: Equatable, Sendable {
    package let started: Bool
    package let notice: String?

    public init(started: Bool, notice: String?) {
        self.started = started
        self.notice = notice
    }
}

public protocol PlaybackPort: Sendable {
    func play(_ request: PlayRequest) -> PlayOutcome
}
