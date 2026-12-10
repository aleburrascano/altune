import Foundation

public struct NewTrack: Equatable, Sendable {
    public static let maximumSources = 16

    public let title: String
    public let artist: String
    public let album: String?
    public let artworkURL: URL?
    public let durationSeconds: Int?
    public let isrc: String?
    public let genre: String?
    public let year: Int?
    public let trackNumber: Int?
    public let mbid: String?
    public let explicit: Bool?
    public let featuredArtists: [String]
    public let sources: [HitSource]

    public init(hit: Hit) {
        title = hit.title
        artist = hit.subtitle ?? ""
        album = hit.album
        artworkURL = hit.imageURL
        durationSeconds = hit.durationSeconds
        isrc = hit.isrc
        genre = hit.genre
        year = hit.year
        trackNumber = hit.trackNumber
        mbid = hit.mbid
        explicit = hit.explicit
        featuredArtists = hit.featuredArtists
        sources = Array(hit.sources.filter { !$0.externalID.isEmpty }.prefix(Self.maximumSources))
    }
}
