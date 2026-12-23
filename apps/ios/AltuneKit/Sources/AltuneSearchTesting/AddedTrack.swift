import AltuneSearch
import Foundation

public struct AddedTrack: Equatable, Hashable, Sendable {
    public let title: String
    public let artist: String
    public package(set) var album: String?
    public package(set) var artworkURL: URL?
    public package(set) var durationSeconds: Int?
    public package(set) var isrc: String?
    public package(set) var genre: String?
    public package(set) var year: Int?
    public package(set) var trackNumber: Int?
    public package(set) var mbid: String?
    public package(set) var explicit: Bool?
    public package(set) var featuredArtists: [String] = []
    public package(set) var sources: [HitSource] = []

    package init(title: String, artist: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.title = title
        self.artist = artist
        fill(&self)
    }

    init(_ track: NewTrack) {
        self.init(title: track.title, artist: track.artist) {
            $0.album = track.album
            $0.artworkURL = track.artworkURL
            $0.durationSeconds = track.durationSeconds
            $0.isrc = track.isrc?.value
            $0.genre = track.genre
            $0.year = track.year
            $0.trackNumber = track.trackNumber
            $0.mbid = track.mbid?.value
            $0.explicit = track.explicit
            $0.featuredArtists = track.featuredArtists
            $0.sources = track.sources
        }
    }
}
