public struct TrackNames: Equatable, Sendable {
    public let title: String?
    public let artist: String?

    package init(title: String?, artist: String?) {
        self.title = title
        self.artist = artist
    }

    package static let unknown = TrackNames(title: nil, artist: nil)

    func filled(from older: TrackNames?) -> TrackNames {
        TrackNames(title: title ?? older?.title, artist: artist ?? older?.artist)
    }
}
