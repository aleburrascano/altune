import AltuneStrings

package enum InFlightPhase: String, CaseIterable, Equatable, Sendable {
    case finding
    case downloading
    case finishing

    package var phase: Phase {
        switch self {
        case .finding: .finding
        case .downloading: .downloading
        case .finishing: .finishing
        }
    }

    package init?(stage: String?) {
        switch stage {
        case "search", "select": self = .finding
        case "download": self = .downloading
        case "tag", "store", "update_track": self = .finishing
        default: return nil
        }
    }
}

public enum Phase: String, Equatable, Sendable {
    case finding
    case downloading
    case finishing
    case done
    case failed
    case retrying

    var rank: Int {
        switch self {
        case .finding: 0
        case .downloading: 1
        case .finishing: 2
        case .done, .failed, .retrying: 3
        }
    }

    public var isFailed: Bool {
        self == .failed || self == .retrying
    }

    var isRunning: Bool {
        rank < Self.done.rank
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
}
