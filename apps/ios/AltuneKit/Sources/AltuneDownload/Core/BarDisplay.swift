import AltuneStrings

public struct BarDisplay: Equatable, Sendable {
    public static let segments: [Phase] = [.finding, .downloading, .finishing]

    public let phase: Phase
    public let activeIndex: Int
    public let count: Int
    public let heading: String
    public let label: String

    public init(_ items: [DownloadEntry]) {
        let phase = Self.aggregate(items)
        let running = items.filter { !$0.phase.isSettled }
        let failed = items.filter { $0.phase.isFailed }.count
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
        let least = unfinished.dropFirst().reduce(first.phase) { lowest, entry in
            entry.phase.rank < lowest.rank ? entry.phase : lowest
        }
        return least.isFailed ? .failed : least
    }

    private static func settledHeading(failed: Int, total: Int) -> String {
        if failed == total { return Strings.Download.Bar.AllFailed.title(count: failed) }
        if failed > 0 {
            return Strings.Download.Bar.AndFailed.title(
                summary: Strings.Download.Bar.Done.title, count: failed)
        }
        return Strings.Download.Bar.Done.title
    }

    private static func runningHeading(_ running: [DownloadEntry], failed: Int) -> String {
        let base = runningSummary(running)
        return failed > 0
            ? Strings.Download.Bar.AndFailed.title(summary: base, count: failed) : base
    }

    private static func runningSummary(_ running: [DownloadEntry]) -> String {
        guard running.count == 1 else {
            return Strings.Download.Bar.Many.title(count: running.count)
        }
        guard let title = running[0].title else { return Strings.Download.Bar.Unnamed.title }
        return Strings.Download.Bar.One.title(title: title)
    }
}
