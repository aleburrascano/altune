import AltuneSearch
import AltuneSearchTesting
import Foundation

struct SentTrack: Equatable {
    let title: String
    let artist: String
    let album: String?
    let artworkURL: URL?
    let durationSeconds: Int?
    let isrc: String?
    let genre: String?
    let year: Int?
    let trackNumber: Int?
    let mbid: String?
    let explicit: Bool?
    let featuredArtists: [String]
    let sources: [HitSource]

    init(_ track: NewTrack) {
        title = track.title
        artist = track.artist
        album = track.album
        artworkURL = track.artworkURL
        durationSeconds = track.durationSeconds
        isrc = track.isrc
        genre = track.genre
        year = track.year
        trackNumber = track.trackNumber
        mbid = track.mbid
        explicit = track.explicit
        featuredArtists = track.featuredArtists
        sources = track.sources
    }

    init(fixtureSong id: String) {
        title = "Song \(id)"
        artist = "Daft Punk"
        album = "Discovery"
        artworkURL = URL(string: "https://img.altune.test/\(id).jpg")
        durationSeconds = 245
        isrc = nil
        genre = nil
        year = 2001
        trackNumber = nil
        mbid = nil
        explicit = nil
        featuredArtists = []
        sources = [HitSource(provider: Provider("deezer"), externalID: ExternalID(id))]
    }
}

extension FakeLibraryServer.Call {
    var sent: SentTrack? {
        guard case .add(let track) = self else { return nil }
        return SentTrack(track)
    }
}
