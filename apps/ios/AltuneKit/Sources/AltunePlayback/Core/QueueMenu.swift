/// What a person can do to one upcoming track in the queue sheet.
public enum QueueMenu {
    public enum Action: Hashable, Sendable {
        case moveToTop
        case moveUp
        case moveDown
        case remove
    }

    public static func title(_ action: Action) -> String {
        switch action {
        case .moveToTop: "Move to Top"
        case .moveUp: "Move Up"
        case .moveDown: "Move Down"
        case .remove: "Remove from Queue"
        }
    }

    /// The moves that would change something, then remove. The first upcoming track cannot move
    /// up and the last cannot move down.
    public static func actions(queueIndex: Int, currentIndex: Int, queueLength: Int) -> [Action] {
        var actions: [Action] = []
        if queueIndex != currentIndex + 1 { actions += [.moveToTop, .moveUp] }
        if queueIndex != queueLength - 1 { actions.append(.moveDown) }
        return actions + [.remove]
    }

    /// Where a move puts the track; nil for remove.
    public static func destination(of action: Action, queueIndex: Int, currentIndex: Int) -> Int? {
        switch action {
        case .moveToTop: currentIndex + 1
        case .moveUp: queueIndex - 1
        case .moveDown: queueIndex + 1
        case .remove: nil
        }
    }

    /// The positions of every upcoming track, last first, so removing them one by one never
    /// shifts the next one to remove.
    public static func upcomingIndices(currentIndex: Int, queueLength: Int) -> [Int] {
        guard queueLength > currentIndex + 1 else { return [] }
        return Array((currentIndex + 1..<queueLength).reversed())
    }

    public static func upNextLabel(count: Int) -> String {
        "Up next · \(count) \(count == 1 ? "track" : "tracks")"
    }
}
