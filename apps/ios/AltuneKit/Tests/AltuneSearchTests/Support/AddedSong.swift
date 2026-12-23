import AltuneSearch
import AltuneSearchTesting
import Foundation

extension AddedTrack {
    static func fixtureSong(_ id: String) -> AddedTrack {
        AddedTrack(title: "Song \(id)", artist: "Daft Punk") {
            $0.album = "Discovery"
            $0.artworkURL = URL(string: "https://img.altune.test/\(id).jpg")
            $0.durationSeconds = 245
            $0.year = 2001
            $0.sources = [HitSource(provider: Provider("deezer"), externalID: ExternalID(id))]
        }
    }
}

extension FakeLibraryServer.Call {
    var added: AddedTrack? {
        guard case .add(let track) = self else { return nil }
        return track
    }
}
