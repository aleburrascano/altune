import Foundation

package struct NewTrack: Equatable, Sendable {
    static let maximumSources = 16

    package var about: FailureSubject? {
        sources.first.map(FailureSubject.source)
    }

    package let title: String
    package let artist: String
    package let album: String?
    package let artworkURL: URL?
    package let durationSeconds: Int?
    package let year: Int?
    package let trackNumber: Int?
    package let mbid: MBID?
    package let explicit: Bool?
    package let sources: [HitSource]

    package init(hit: Hit, from album: Hit? = nil) {
        title = hit.title
        artist = hit.subtitle ?? ""
        self.album = hit.album ?? album?.title
        artworkURL = hit.imageURL ?? album?.imageURL
        durationSeconds = hit.durationSeconds
        year = hit.year ?? album?.year
        trackNumber = hit.trackNumber
        mbid = hit.mbid
        explicit = hit.explicit
        sources = Array(hit.sources.prefix(Self.maximumSources))
    }
}
