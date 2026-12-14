public struct SavedQueue: Equatable, Sendable {
    public let trackIDs: [String]
    public let naturalOrder: [String]
    public let currentIndex: Int
    public let positionMs: Int
    public let shuffled: Bool
    public let repeatMode: RepeatMode
    public let currentTrack: QueueTrack?
    public let source: QueueSource?
    public let currentTrackUnavailable: Bool

    public init(
        trackIDs: [String],
        naturalOrder: [String],
        currentIndex: Int,
        positionMs: Int,
        shuffled: Bool,
        repeatMode: RepeatMode,
        currentTrack: QueueTrack? = nil,
        source: QueueSource? = nil,
        currentTrackUnavailable: Bool = false
    ) {
        self.source = source
        self.currentTrackUnavailable = currentTrackUnavailable
        self.trackIDs = trackIDs
        self.naturalOrder = naturalOrder
        self.currentIndex = currentIndex
        self.positionMs = positionMs
        self.shuffled = shuffled
        self.repeatMode = repeatMode
        self.currentTrack = currentTrack
    }
}

public struct QueueToSave: Equatable, Sendable {
    public let trackIDs: [String]
    public let naturalOrder: [String]
    public let currentIndex: Int
    public let positionMs: Int
    public let shuffled: Bool
    public let repeatMode: RepeatMode
    public let source: QueueSource?

    public init(
        trackIDs: [String],
        naturalOrder: [String],
        currentIndex: Int,
        positionMs: Int,
        shuffled: Bool,
        repeatMode: RepeatMode,
        source: QueueSource? = nil
    ) {
        self.source = source
        self.trackIDs = trackIDs
        self.naturalOrder = naturalOrder
        self.currentIndex = currentIndex
        self.positionMs = positionMs
        self.shuffled = shuffled
        self.repeatMode = repeatMode
    }
}

public struct QueuePosition: Equatable, Sendable {
    public let currentIndex: Int
    public let trackID: String
    public let positionMs: Int

    public init(currentIndex: Int, trackID: String, positionMs: Int) {
        self.currentIndex = currentIndex
        self.trackID = trackID
        self.positionMs = positionMs
    }
}

extension QueueToSave {
    func positionUpdate(since saved: QueueToSave?) -> QueuePosition? {
        guard let saved, saved.positionMs != positionMs,
            saved.trackIDs == trackIDs, saved.naturalOrder == naturalOrder,
            saved.currentIndex == currentIndex, saved.shuffled == shuffled,
            saved.repeatMode == repeatMode, saved.source == source,
            trackIDs.indices.contains(currentIndex)
        else { return nil }
        return QueuePosition(
            currentIndex: currentIndex, trackID: trackIDs[currentIndex], positionMs: positionMs)
    }
}

public struct RestoredQueue: Equatable, Sendable {
    public let state: QueueState
    public let positionMs: Int
}

public enum SavedQueueRules {
    public static let maxSavedIDs = 10_000

    public static func toSave(
        _ state: QueueState,
        entries: [String: QueueTrack],
        positionMs: Int,
        source: QueueSource? = nil
    ) -> QueueToSave? {
        let ids = libraryIDs(entries, state.order)
        guard !ids.isEmpty, ids.count <= maxSavedIDs else { return nil }
        return QueueToSave(
            trackIDs: ids,
            naturalOrder: libraryIDs(entries, state.natural),
            currentIndex: savedCurrentIndex(state, entries: entries, ids: ids),
            positionMs: max(0, positionMs),
            shuffled: state.shuffled,
            repeatMode: state.repeatMode,
            source: source
        )
    }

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
