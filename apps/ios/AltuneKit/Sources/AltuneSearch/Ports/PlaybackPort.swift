import Foundation

public enum PlayRequest: Equatable, Sendable {
    case library(tracks: [PlayTrack])
    case preview(url: URL, title: String)
}

public struct PlayOutcome: Equatable, Sendable {
    public let started: Bool
    public let notice: String?

    public init(started: Bool, notice: String?) {
        self.started = started
        self.notice = notice
    }
}

public protocol PlaybackPort: Sendable {
    func play(_ request: PlayRequest) -> PlayOutcome
}
