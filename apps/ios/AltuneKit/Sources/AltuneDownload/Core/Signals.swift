/// What one frame means to the app: a lifecycle event for the live bar, a library refresh, and
/// the track whose audio the server just replaced, so a cached or pinned copy is stale.
public struct Signal: Equatable, Sendable {
    public let recognised: Bool
    public let lifecycle: LifecycleEvent?
    public let libraryChanged: Bool
    public let audioReplacedTrackID: String?

    static let unknown = Signal(
        recognised: false, lifecycle: nil, libraryChanged: false, audioReplacedTrackID: nil)
    static let ignored = Signal(
        recognised: true, lifecycle: nil, libraryChanged: false, audioReplacedTrackID: nil)
    static let libraryOnly = Signal(
        recognised: true, lifecycle: nil, libraryChanged: true, audioReplacedTrackID: nil)
}

/// The table from event names to signals. The shared cases in
/// `packages/test-cases/download/signals.json` hold web and Swift to the same answers; only
/// `audioReplacedTrackID` is Swift's own, because the web has no audio cache to invalidate.
public enum Signals {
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
        "resync",
    ]

    private static let acquisitionEvents: Set<String> = [
        "track_acquisition_started",
        "track_acquisition_progress",
        "track_acquisition_completed",
        "track_acquisition_failed",
        "track_replace_failed",
        "track_deleted",
    ]

    public static func of(_ frame: ServerFrame) -> Signal {
        if libraryEvents.contains(frame.event) { return .libraryOnly }
        guard let trackID = text(frame.data["track_id"]) else {
            return acquisitionEvents.contains(frame.event) ? .ignored : .unknown
        }
        switch frame.event {
        case "track_acquisition_started":
            return changing(.started(trackID: trackID, meta: meta(frame)))
        case "track_acquisition_completed":
            return changing(.completed(trackID: trackID), audioReplaced: trackID)
        case "track_acquisition_failed":
            return changing(.failed(trackID: trackID))
        case "track_replace_failed":
            return changing(.replaceFailed(trackID: trackID))
        case "track_deleted":
            return changing(.deleted(trackID: trackID))
        case "track_acquisition_progress":
            return progress(frame, trackID)
        default:
            return .unknown
        }
    }

    private static func changing(_ event: LifecycleEvent, audioReplaced: String? = nil) -> Signal {
        Signal(
            recognised: true, lifecycle: event, libraryChanged: true,
            audioReplacedTrackID: audioReplaced)
    }

    private static func progress(_ frame: ServerFrame, _ trackID: String) -> Signal {
        guard let phase = Phase.ofStage(text(frame.data["stage"])) else { return .ignored }
        return Signal(
            recognised: true,
            lifecycle: .progressed(trackID: trackID, phase: phase, meta: meta(frame)),
            libraryChanged: false,
            audioReplacedTrackID: nil
        )
    }

    private static func meta(_ frame: ServerFrame) -> Meta {
        Meta(title: text(frame.data["title"]), artist: text(frame.data["artist"]))
    }

    private static func text(_ value: JSONValue?) -> String? {
        guard let text = value?.text, !text.isEmpty else { return nil }
        return text
    }
}
