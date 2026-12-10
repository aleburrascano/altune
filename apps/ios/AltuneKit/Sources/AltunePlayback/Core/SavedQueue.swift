/// What `GET /v1/playback/queue-state` holds. Ids are library track ids.
public struct SavedQueue: Equatable, Sendable {
    public let trackIDs: [String]
    public let naturalOrder: [String]
    public let currentIndex: Int
    public let positionMs: Int
    public let shuffled: Bool
    public let repeatMode: RepeatMode
    /// The track at `currentIndex`, so the player can show it before the library has loaded.
    public let currentTrack: QueueTrack?

    public init(
        trackIDs: [String],
        naturalOrder: [String],
        currentIndex: Int,
        positionMs: Int,
        shuffled: Bool,
        repeatMode: RepeatMode,
        currentTrack: QueueTrack? = nil
    ) {
        self.trackIDs = trackIDs
        self.naturalOrder = naturalOrder
        self.currentIndex = currentIndex
        self.positionMs = positionMs
        self.shuffled = shuffled
        self.repeatMode = repeatMode
        self.currentTrack = currentTrack
    }
}

/// What `PUT /v1/playback/queue-state` is sent.
public struct QueueToSave: Equatable, Sendable {
    public let trackIDs: [String]
    public let naturalOrder: [String]
    public let currentIndex: Int
    public let positionMs: Int
    public let shuffled: Bool
    public let repeatMode: RepeatMode

    public init(
        trackIDs: [String],
        naturalOrder: [String],
        currentIndex: Int,
        positionMs: Int,
        shuffled: Bool,
        repeatMode: RepeatMode
    ) {
        self.trackIDs = trackIDs
        self.naturalOrder = naturalOrder
        self.currentIndex = currentIndex
        self.positionMs = positionMs
        self.shuffled = shuffled
        self.repeatMode = repeatMode
    }
}

public struct RestoredQueue: Equatable, Sendable {
    public let state: QueueState
    public let positionMs: Int
}

/// The rules for saving the queue and rebuilding it from what the server kept. The cases in
/// `packages/test-cases/playback/saved-queue.json` are the one source of them.
public enum SavedQueueRules {
    /// The server refuses more ids than this, so a longer queue is not saved.
    public static let maxSavedIDs = 10_000

    /// The queue as the server stores it: library tracks only (a preview has no id). Nil when
    /// there is nothing to save, or too much.
    public static func toSave(
        _ state: QueueState,
        entries: [String: QueueTrack],
        positionMs: Int
    ) -> QueueToSave? {
        let ids = libraryIDs(entries, state.order)
        guard !ids.isEmpty, ids.count <= maxSavedIDs else { return nil }
        return QueueToSave(
            trackIDs: ids,
            naturalOrder: libraryIDs(entries, state.natural),
            currentIndex: savedCurrentIndex(state, entries: entries, ids: ids),
            positionMs: max(0, positionMs),
            shuffled: state.shuffled,
            repeatMode: state.repeatMode
        )
    }

    /// The saved queue limited to the tracks the person still has. Nil when none are left. The
    /// position is kept only when the track that was playing survived.
    public static func restored(_ saved: SavedQueue, available: Set<String>) -> RestoredQueue? {
        let kept = saved.trackIDs.filter { available.contains($0) }
        guard !kept.isEmpty else { return nil }
        let natural = saved.naturalOrder.filter { available.contains($0) }
        let consistent = saved.shuffled && sameKeys(natural, kept)
        let current = restoredCurrent(saved, kept: kept)
        let savedKey = key(of: saved.trackIDs, at: saved.currentIndex)
        let survived = savedKey != nil && kept[current] == savedKey
        let state = QueueState(
            order: kept,
            natural: consistent ? natural : kept,
            current: current,
            repeatMode: saved.repeatMode,
            shuffled: consistent
        )
        return RestoredQueue(state: state, positionMs: survived ? saved.positionMs : 0)
    }

    private static func key(of keys: [String], at index: Int) -> String? {
        index >= 0 && index < keys.count ? keys[index] : nil
    }

    private static func libraryIDs(_ entries: [String: QueueTrack], _ keys: [String]) -> [String] {
        keys.compactMap { entries[$0]?.trackID }
    }

    private static func savedCurrentIndex(
        _ state: QueueState,
        entries: [String: QueueTrack],
        ids: [String]
    ) -> Int {
        guard let key = state.currentKey, entries[key]?.trackID != nil else { return 0 }
        let before = libraryIDs(entries, Array(state.order[..<state.current])).count
        return min(before, max(ids.count - 1, 0))
    }

    private static func sameKeys(_ first: [String], _ second: [String]) -> Bool {
        var counts: [String: Int] = [:]
        for key in first { counts[key, default: 0] += 1 }
        for key in second { counts[key, default: 0] -= 1 }
        return counts.values.allSatisfy { $0 == 0 }
    }

    private static func restoredCurrent(_ saved: SavedQueue, kept: [String]) -> Int {
        if let savedKey = key(of: saved.trackIDs, at: saved.currentIndex) {
            let found = PlayQueue.occurrence(
                in: kept, of: savedKey,
                rank: PlayQueue.rank(in: saved.trackIDs, at: saved.currentIndex))
            if found >= 0 { return found }
        }
        return min(max(saved.currentIndex, 0), kept.count - 1)
    }
}
