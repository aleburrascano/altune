import AltuneShared

package enum Signal: Equatable, Sendable {
    case unknown
    case ignored
    case eventsLost
    case library
    case news(TrackID, TrackNews)

    package var changesLibrary: Bool {
        switch self {
        case .unknown, .ignored, .news(_, .progressed): false
        case .eventsLost, .library, .news: true
        }
    }
}

extension Signal {
    private static let libraryEvents: Set<String> = [
        "track_added_to_library",
        "track_added_to_playlist",
        "tracks_added_to_playlist",
        "track_removed_from_playlist",
        "tracks_removed_from_playlist",
        "playlist_created",
        "playlist_deleted",
        "playlist_renamed",
        "playlist_reordered",
    ]

    private static let newsReaders: [String: @Sendable (ServerFrame) -> TrackNews?] = [
        "track_acquisition_started": { .started($0.names) },
        "track_acquisition_progress": { frame in
            InFlightPhase(stage: frame.text("stage")).map { .progressed($0, frame.names) }
        },
        "track_acquisition_completed": { _ in .completed },
        "track_acquisition_failed": { .failed(ErrorReason(sent: $0.text("reason"))) },
        "track_replace_failed": { _ in .replaceFailed },
        "track_deleted": { _ in .deleted },
    ]

    package init(_ frame: ServerFrame) {
        if frame.event == "resync" {
            self = .eventsLost
        } else if Self.libraryEvents.contains(frame.event) {
            self = .library
        } else if let readNews = Self.newsReaders[frame.event] {
            let trackID = frame.text("track_id").map(TrackID.init)
            self = trackID.flatMap { id in readNews(frame).map { .news(id, $0) } } ?? .ignored
        } else {
            self = .unknown
        }
    }
}

extension ServerFrame {
    fileprivate var names: TrackNames {
        TrackNames(title: text("title"), artist: text("artist"))
    }

    fileprivate func text(_ field: String) -> String? {
        guard let text = data[field]?.text, !text.isEmpty else { return nil }
        return text
    }
}
