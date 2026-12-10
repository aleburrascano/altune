/// Where one acquisition is. `finding`, `downloading` and `finishing` are in flight, in that
/// order; `done` and `failed` are settled.
public enum Phase: String, Equatable, Sendable, CaseIterable {
    case finding
    case downloading
    case finishing
    case done
    case failed

    public var rank: Int {
        switch self {
        case .finding: 0
        case .downloading: 1
        case .finishing: 2
        case .done, .failed: 3
        }
    }

    public var isSettled: Bool {
        self == .done || self == .failed
    }

    /// The words the live bar and the downloads list show for this phase.
    public var label: String {
        switch self {
        case .finding: "Finding source…"
        case .downloading: "Downloading…"
        case .finishing: "Finishing up…"
        case .done: "Done"
        case .failed: "Failed"
        }
    }

    /// The in-flight phase of an acquisition stage the server names, or nil for a stage this app
    /// does not know (it is ignored, never guessed).
    public static func ofStage(_ stage: String?) -> Phase? {
        switch stage {
        case "search", "select": .finding
        case "download": .downloading
        case "tag", "store", "update_track": .finishing
        default: nil
        }
    }
}
