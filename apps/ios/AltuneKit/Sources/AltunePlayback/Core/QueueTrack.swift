import Foundation

/// What the player needs to know about one queued track. A library track's `key` is its id; a
/// preview's key is `preview:` and its url, and it has no `trackID`.
public struct QueueTrack: Equatable, Sendable {
    public let key: String
    public let trackID: String?
    public let title: String
    public let artist: String
    public let artworkURL: URL?
    public let durationSeconds: Double?
    public let previewURL: URL?

    public init(
        key: String,
        trackID: String?,
        title: String,
        artist: String,
        artworkURL: URL? = nil,
        durationSeconds: Double? = nil,
        previewURL: URL? = nil
    ) {
        self.key = key
        self.trackID = trackID
        self.title = title
        self.artist = artist
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
        self.previewURL = previewURL
    }

    private static let previewPrefix = "preview:"
    private static let unknownArtist = "Unknown artist"
    private static let previewArtist = "Preview"

    public static func library(
        id: String,
        title: String,
        artist: String?,
        artworkURL: URL? = nil,
        durationSeconds: Double? = nil
    ) -> QueueTrack {
        QueueTrack(
            key: id,
            trackID: id,
            title: title,
            artist: artist ?? unknownArtist,
            artworkURL: artworkURL,
            durationSeconds: durationSeconds
        )
    }

    public static func preview(url: URL, title: String) -> QueueTrack {
        QueueTrack(
            key: "\(previewPrefix)\(url.absoluteString)",
            trackID: nil,
            title: title,
            artist: previewArtist,
            previewURL: url
        )
    }
}
