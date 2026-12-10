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
    /// The search result this track came from, for the listen events. Nil when it did not come
    /// from a search.
    public let resultSignature: String?
    public let searchID: String?

    public init(
        key: String,
        trackID: String?,
        title: String,
        artist: String,
        artworkURL: URL? = nil,
        durationSeconds: Double? = nil,
        previewURL: URL? = nil,
        resultSignature: String? = nil,
        searchID: String? = nil
    ) {
        self.key = key
        self.trackID = trackID
        self.title = title
        self.artist = artist
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
        self.previewURL = previewURL
        self.resultSignature = resultSignature
        self.searchID = searchID
    }

    private static let previewPrefix = "preview:"
    private static let unknownArtist = "Unknown artist"
    private static let previewArtist = "Preview"

    public static func library(
        id: String,
        title: String,
        artist: String?,
        artworkURL: URL? = nil,
        durationSeconds: Double? = nil,
        resultSignature: String? = nil,
        searchID: String? = nil
    ) -> QueueTrack {
        QueueTrack(
            key: id,
            trackID: id,
            title: title,
            artist: artist ?? unknownArtist,
            artworkURL: artworkURL,
            durationSeconds: durationSeconds,
            resultSignature: resultSignature,
            searchID: searchID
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
