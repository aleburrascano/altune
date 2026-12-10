public enum RepeatMode: String, Sendable, Equatable, CaseIterable {
    case off
    case all
    case one

    public var next: RepeatMode {
        switch self {
        case .off: return .all
        case .all: return .one
        case .one: return .off
        }
    }
}

/// The play queue as keys. `order` is the play order, `natural` the list order that unshuffling
/// restores, and `current` the position in `order` (`-1` when empty). A key may repeat.
public struct QueueState: Equatable, Sendable {
    public var order: [String]
    public var natural: [String]
    public var current: Int
    public var repeatMode: RepeatMode
    public var shuffled: Bool

    public init(
        order: [String] = [],
        natural: [String] = [],
        current: Int = -1,
        repeatMode: RepeatMode = .off,
        shuffled: Bool = false
    ) {
        self.order = order
        self.natural = natural
        self.current = current
        self.repeatMode = repeatMode
        self.shuffled = shuffled
    }

    public static let empty = QueueState()

    public var currentKey: String? {
        key(at: current)
    }

    public func key(at index: Int) -> String? {
        isPosition(index, in: order) ? order[index] : nil
    }
}

public struct QueueStep: Equatable, Sendable {
    public let state: QueueState
    /// The key to start playing, or nil when nothing starts.
    public let play: String?

    public init(state: QueueState, play: String?) {
        self.state = state
        self.play = play
    }
}

private func isPosition(_ index: Int, in keys: [String]) -> Bool {
    index >= 0 && index < keys.count
}

/// The queue rules. The cases in `packages/test-cases/playback` are the one source of them; the
/// web player runs the same files.
public enum PlayQueue {
    /// How many equal keys come before `index`: tells repeated keys apart.
    public static func rank(in keys: [String], at index: Int) -> Int {
        guard isPosition(index, in: keys) else { return 0 }
        return keys[..<index].filter { $0 == keys[index] }.count
    }

    /// The position of the `rank`-th copy of `key`, or the last copy when there are fewer; `-1`
    /// when there is none.
    public static func occurrence(in keys: [String], of key: String, rank: Int) -> Int {
        let positions = keys.indices.filter { keys[$0] == key }
        guard !positions.isEmpty else { return -1 }
        return positions[min(max(rank, 0), positions.count - 1)]
    }

    public static func load(_ state: QueueState, keys: [String], start: Int) -> QueueState {
        var next = state
        next.order = keys
        next.natural = keys
        next.current = min(max(start, 0), keys.count - 1)
        next.shuffled = false
        return next
    }

    public static func shuffle(_ state: QueueState, seed: UInt32) -> QueueState {
        var next = state
        next.shuffled = true
        guard let key = state.currentKey else { return next }
        let rest = state.order.enumerated().filter { $0.offset != state.current }.map(\.element)
        next.order = [key] + SeededShuffle.shuffled(rest, seed: seed)
        next.current = 0
        return next
    }

    public static func unshuffle(_ state: QueueState) -> QueueState {
        var next = state
        next.order = state.natural
        next.current = state.natural.isEmpty ? -1 : max(naturalPositionOfCurrent(state), 0)
        next.shuffled = false
        return next
    }

    public static func skipNext(_ state: QueueState) -> QueueStep {
        guard !state.order.isEmpty else { return stay(state) }
        let next = state.current + 1
        if next < state.order.count { return move(state, to: next) }
        return state.repeatMode == .all ? move(state, to: 0) : stay(state)
    }

    /// A track ended on its own.
    public static func advance(_ state: QueueState) -> QueueStep {
        if state.repeatMode == .one, !state.order.isEmpty { return move(state, to: state.current) }
        return skipNext(state)
    }

    public static func skipPrevious(_ state: QueueState) -> QueueStep {
        guard !state.order.isEmpty else { return stay(state) }
        if state.current > 0 { return move(state, to: state.current - 1) }
        return move(state, to: state.repeatMode == .all ? state.order.count - 1 : 0)
    }

    public static func jump(_ state: QueueState, to index: Int) -> QueueStep {
        isPosition(index, in: state.order) ? move(state, to: index) : stay(state)
    }

    public static func moveEntry(_ state: QueueState, from: Int, to target: Int) -> QueueState {
        let valid = isPosition(from, in: state.order) && isPosition(target, in: state.order)
        guard from != target, valid else { return state }
        var order = state.order
        let key = order.remove(at: from)
        order.insert(key, at: target)
        var next = state
        next.order = order
        next.natural = state.shuffled ? state.natural : order
        next.current = currentAfterMove(state.current, from: from, to: target)
        return next
    }

    public static func removeEntry(_ state: QueueState, at index: Int) -> QueueState {
        guard let key = state.key(at: index) else { return state }
        var order = state.order
        order.remove(at: index)
        var next = state
        next.order = order
        next.natural =
            state.shuffled
            ? withoutOccurrence(state.natural, of: key, rank: rank(in: state.order, at: index))
            : order
        next.current = currentAfterRemoval(state, removed: index, left: order.count)
        return next
    }

    public static func playNext(_ state: QueueState, key: String) -> QueueState {
        var order = state.order
        order.insert(key, at: min(state.current + 1, order.count))
        var next = state
        next.order = order
        if state.shuffled {
            var natural = state.natural
            let slot = state.current < 0 ? 0 : naturalPositionOfCurrent(state) + 1
            natural.insert(key, at: min(max(slot, 0), natural.count))
            next.natural = natural
        } else {
            next.natural = order
        }
        next.current = max(state.current, 0)
        return next
    }

    public static func enqueue(_ state: QueueState, key: String) -> QueueState {
        var next = state
        next.order.append(key)
        next.natural.append(key)
        next.current = max(state.current, 0)
        return next
    }

    private static func naturalPositionOfCurrent(_ state: QueueState) -> Int {
        guard let key = state.currentKey else { return -1 }
        return occurrence(
            in: state.natural, of: key, rank: rank(in: state.order, at: state.current))
    }

    private static func stay(_ state: QueueState) -> QueueStep {
        QueueStep(state: state, play: nil)
    }

    private static func move(_ state: QueueState, to index: Int) -> QueueStep {
        var next = state
        next.current = index
        return QueueStep(state: next, play: state.key(at: index))
    }

    private static func currentAfterMove(_ current: Int, from: Int, to target: Int) -> Int {
        if from == current { return target }
        if from < current, target >= current { return current - 1 }
        if from > current, target <= current { return current + 1 }
        return current
    }

    private static func currentAfterRemoval(_ state: QueueState, removed: Int, left: Int) -> Int {
        if left == 0 { return -1 }
        if removed < state.current { return state.current - 1 }
        return removed == state.current ? min(state.current, left - 1) : state.current
    }

    private static func withoutOccurrence(_ keys: [String], of key: String, rank: Int) -> [String] {
        let dropped = occurrence(in: keys, of: key, rank: rank)
        return keys.enumerated().filter { $0.offset != dropped }.map(\.element)
    }
}
