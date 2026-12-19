import Foundation

public enum PlayRequest: Equatable, Sendable {
    case library(tracks: [PlayTrack])
    case preview(url: URL, title: String)

    package static func tracks(_ tracks: [PlayTrack], from origin: SearchID?) -> PlayRequest? {
        guard !tracks.isEmpty else { return nil }
        return .library(tracks: tracks.map { $0.found(in: origin) })
    }

    package static func hit(_ hit: Hit, from origin: SearchID?) -> PlayRequest? {
        if let track = hit.playableTrack { return tracks([track], from: origin) }
        return hit.previewURL.map { .preview(url: $0, title: hit.title) }
    }
}
