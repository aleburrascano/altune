import AltuneStrings

public enum QueueMenu {
    public enum Action: Hashable, Sendable {
        case moveToTop
        case moveUp
        case moveDown
        case remove
    }

    public static func title(_ action: Action) -> String {
        switch action {
        case .moveToTop: Strings.Playback.Queue.MoveToTop.action
        case .moveUp: Strings.Playback.Queue.MoveUp.action
        case .moveDown: Strings.Playback.Queue.MoveDown.action
        case .remove: Strings.Playback.Queue.RemoveFromQueue.action
        }
    }

    public static func actions(queueIndex: Int, currentIndex: Int, queueLength: Int) -> [Action] {
        var actions: [Action] = []
        if queueIndex != currentIndex + 1 { actions += [.moveToTop, .moveUp] }
        if queueIndex != queueLength - 1 { actions.append(.moveDown) }
        return actions + [.remove]
    }

    public static func destination(of action: Action, queueIndex: Int, currentIndex: Int) -> Int? {
        switch action {
        case .moveToTop: currentIndex + 1
        case .moveUp: queueIndex - 1
        case .moveDown: queueIndex + 1
        case .remove: nil
        }
    }

    public static func upcomingIndices(currentIndex: Int, queueLength: Int) -> [Int] {
        guard queueLength > currentIndex + 1 else { return [] }
        return Array((currentIndex + 1..<queueLength).reversed())
    }

    public static func upNextLabel(count: Int) -> String {
        Strings.Playback.Queue.UpNext.count(count: count)
    }
}
