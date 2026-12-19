import Foundation

public struct NewTrack: Equatable, Sendable {
    package static let maximumSources = 16

    package var about: String? {
        sources.first?.reference
    }

    public let title: String
    public let artist: String
    public let album: String?
    public let artworkURL: URL?
    public let durationSeconds: Int?
    package let isrc: String?
    package let genre: String?
    public let year: Int?
    package let trackNumber: Int?
    package let mbid: String?
    package let explicit: Bool?
    package let featuredArtists: [String]
    package let sources: [HitSource]

    package init(hit: Hit, from album: Hit? = nil) {
        title = hit.title
        artist = hit.subtitle ?? ""
        self.album = hit.album ?? album?.title
        artworkURL = hit.imageURL ?? album?.imageURL
        durationSeconds = hit.durationSeconds
        isrc = hit.isrc
        genre = hit.genre
        year = hit.year ?? album?.year
        trackNumber = hit.trackNumber
        mbid = hit.mbid
        explicit = hit.explicit
        featuredArtists = hit.featuredArtists
        sources = Array(
            hit.sources.filter { !$0.externalID.value.isEmpty }.prefix(Self.maximumSources))
    }
}
