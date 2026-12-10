/// What the live bar says for the entries it follows. Web's `core/barDisplay.ts` is the same
/// rule; `packages/test-cases/download/bar-display.json` holds both to it.
public struct BarDisplay: Equatable, Sendable {
    /// The phases the bar draws as segments, in order.
    public static let segments: [Phase] = [.finding, .downloading, .finishing]

    public let phase: Phase
    /// The segment that pulses; `segments.count` when everything settled, so all are filled.
    public let activeIndex: Int
    public let count: Int
    public let heading: String
    public let label: String

    public init(_ items: [DownloadEntry]) {
        let phase = Self.aggregate(items)
        let running = items.filter { !$0.phase.isSettled }
        let failed = items.filter { $0.phase == .failed }.count
        self.phase = phase
        self.label = phase.label
        if running.isEmpty && !items.isEmpty {
            self.activeIndex = Self.segments.count
            self.count = items.count
            self.heading = Self.settledHeading(failed: failed, total: items.count)
        } else {
            self.activeIndex = Self.segments.firstIndex(of: phase) ?? -1
            self.count = running.count
            self.heading = Self.runningHeading(running, failed: failed)
        }
    }

    private static func aggregate(_ items: [DownloadEntry]) -> Phase {
        guard !items.isEmpty else { return .finding }
        let unfinished = items.filter { $0.phase != .done }
        guard let first = unfinished.first else { return .done }
        return unfinished.dropFirst().reduce(first.phase) { lowest, entry in
            entry.phase.rank < lowest.rank ? entry.phase : lowest
        }
    }

    private static func settledHeading(failed: Int, total: Int) -> String {
        if failed == total { return "\(failed) failed" }
        if failed > 0 { return "Done, \(failed) failed" }
        return "Done"
    }

    private static func runningHeading(_ running: [DownloadEntry], failed: Int) -> String {
        let base =
            running.count == 1
            ? "Downloading \"\(running[0].title ?? "track")\""
            : "Downloading \(running.count) tracks"
        return failed > 0 ? "\(base), \(failed) failed" : base
    }
}
