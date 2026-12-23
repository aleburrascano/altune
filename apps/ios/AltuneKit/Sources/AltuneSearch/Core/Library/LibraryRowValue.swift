import AltuneStrings

public struct LibraryRowValue: Equatable, Sendable, Identifiable {
    public let id: TrackID
    public let title: String
    public let line: String
    public let status: String

    package init(_ track: LibraryTrack) {
        id = track.id
        title = track.title
        line = DetailLine.joining([track.artist, track.album].compactMap { $0 })
        status = DetailLine.joining(
            [
                track.durationSeconds.map { DurationText.minutesAndSeconds($0) },
                Self.statusText(track.status),
            ]
            .compactMap { $0 })
    }

    private static func statusText(_ status: OwnedStatus) -> String {
        switch status {
        case .pending:
            return Strings.Library.Track.Pending.status
        case .failed:
            return Strings.Search.Library.Failed.status
        case .ready, .unknown:
            return Strings.Library.Track.Ready.status
        }
    }
}
