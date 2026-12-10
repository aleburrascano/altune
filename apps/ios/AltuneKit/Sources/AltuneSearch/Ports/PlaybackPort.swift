import Foundation

public struct PlayTrack: Equatable, Sendable {
    public let trackID: String
    public let title: String
    public let artist: String?
    public let artworkURL: URL?
    public let durationSeconds: Int?

    public init(
        trackID: String,
        title: String,
        artist: String?,
        artworkURL: URL?,
        durationSeconds: Int?
    ) {
        self.trackID = trackID
        self.title = title
        self.artist = artist
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
    }
}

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

public struct PlayerComingSoon: PlaybackPort {
    public static let notice = "The player is coming soon."

    public init() {}

    public func play(_ request: PlayRequest) -> PlayOutcome {
        PlayOutcome(started: false, notice: Self.notice)
    }
}
