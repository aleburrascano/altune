import AltuneStrings

public enum Phase: String, Equatable, Sendable, CaseIterable {
    case finding
    case downloading
    case finishing
    case done
    case failed
    case retrying

    public var rank: Int {
        switch self {
        case .finding: 0
        case .downloading: 1
        case .finishing: 2
        case .done, .failed, .retrying: 3
        }
    }

    public func confirms(_ expected: Phase) -> Bool {
        guard expected != .failed else { return self == .failed }
        return self != .failed && rank >= expected.rank
    }

    public var isFailed: Bool {
        self == .failed || self == .retrying
    }

    public var isSettled: Bool {
        self == .done || isFailed
    }

    public var label: String {
        switch self {
        case .finding: Strings.Download.Phase.Finding.status
        case .downloading: Strings.Download.Phase.Downloading.status
        case .finishing: Strings.Download.Phase.Finishing.status
        case .done: Strings.Download.Phase.Done.status
        case .failed, .retrying: Strings.Download.Phase.Failed.status
        }
    }

    public static func ofStage(_ stage: String?) -> Phase? {
        switch stage {
        case "search", "select": .finding
        case "download": .downloading
        case "tag", "store", "update_track": .finishing
        default: nil
        }
    }
}
