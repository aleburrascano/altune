import AltuneSearch
import AltuneSearchTesting
import Foundation

extension AddedTrack {
    static func fixtureSong(_ id: String) -> AddedTrack {
        AddedTrack(
            title: "Song \(id)", artist: "Daft Punk", album: "Discovery",
            artworkURL: URL(string: "https://img.altune.test/\(id).jpg"), durationSeconds: 245,
            isrc: nil, genre: nil, year: 2001, trackNumber: nil, mbid: nil, explicit: nil,
            featuredArtists: [],
            sources: [HitSource(provider: Provider("deezer"), externalID: ExternalID(id))])
    }
}

extension FakeLibraryServer.Call {
    var added: AddedTrack? {
        guard case .add(let track) = self else { return nil }
        return track
    }
}
