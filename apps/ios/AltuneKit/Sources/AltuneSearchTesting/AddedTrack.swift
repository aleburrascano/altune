import AltuneSearch
import Foundation

public struct AddedTrack: Equatable, Hashable, Sendable {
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

    public init(
        title: String,
        artist: String,
        album: String?,
        artworkURL: URL?,
        durationSeconds: Int?,
        isrc: String?,
        genre: String?,
        year: Int?,
        trackNumber: Int?,
        mbid: String?,
        explicit: Bool?,
        featuredArtists: [String],
        sources: [HitSource]
    ) {
        self.title = title
        self.artist = artist
        self.album = album
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
        self.isrc = isrc
        self.genre = genre
        self.year = year
        self.trackNumber = trackNumber
        self.mbid = mbid
        self.explicit = explicit
        self.featuredArtists = featuredArtists
        self.sources = sources
    }

    init(_ track: NewTrack) {
        self.init(
            title: track.title, artist: track.artist, album: track.album,
            artworkURL: track.artworkURL, durationSeconds: track.durationSeconds,
            isrc: track.isrc?.value,
            genre: track.genre, year: track.year, trackNumber: track.trackNumber,
            mbid: track.mbid?.value,
            explicit: track.explicit, featuredArtists: track.featuredArtists,
            sources: track.sources)
    }
}
