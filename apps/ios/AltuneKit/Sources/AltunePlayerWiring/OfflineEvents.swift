import AltuneTelemetry

public enum OfflineEvents {
    public static func saveSize(forCount count: Int) -> EventSaveRequestedSaveSize {
        switch count {
        case ..<2: .song
        case 2...50: .playlistUpTo50
        default: .playlistOver50
        }
    }

    public static func removeFinished<Start: RemoveFinishedStarts>(
        _ journey: Journey<Start>,
        requested: Int,
        failed: Int
    ) -> ClientEvent? {
        ClientEvent.endRemoveFinished(
            journey: journey, requested: requested, removed: max(requested - failed, 0),
            leftBehind: failed)
    }
}
