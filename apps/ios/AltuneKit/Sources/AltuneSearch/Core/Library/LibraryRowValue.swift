import AltuneStrings

public struct LibraryRowValue: Equatable, Sendable, Identifiable {
    public let id: TrackID
    public let title: String
    public let line: String
    public let status: String

    package init(_ track: LibraryTrack) {
        id = track.id
        title = track.title
        line = Format.line([track.artist, track.album].compactMap { $0 })
        status = Format.line(
            [
                track.durationSeconds.map { Format.duration(seconds: $0) },
                Self.statusText(track.status),
            ]
            .compactMap { $0 })
    }

    private static func statusText(_ status: OwnedStatus) -> String {
        switch status {
        case .pending:
            return Strings.Library.Track.Pending.status
        case .failed:
            return Strings.Library.Track.Failed.status
        case .ready, .unknown:
            return Strings.Library.Track.Ready.status
        }
    }
}
