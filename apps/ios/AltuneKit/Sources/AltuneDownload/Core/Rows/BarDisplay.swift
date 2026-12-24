import AltuneStrings

public struct BarDisplay: Equatable, Sendable {
    public static let segmentCount = InFlightPhase.allCases.count

    package let phase: Phase
    public let heading: String
    public let namedTrackID: TrackID?

    package init?(_ items: [ShownDownload], isPart: Bool = false) {
        guard !items.isEmpty else { return nil }
        self.phase = Self.leastPhase(items)
        self.heading = Self.heading(items, isPart: isPart)
        self.namedTrackID = Self.named(items)?.trackID
    }

    public var isFailed: Bool { phase.isFailed }
    public var activeIndex: Int { phase.rank }
    public var label: String { phase.label }

    public var spokenSummary: String {
        phase.isRunning
            ? Strings.Download.Bar.Summary.label(heading: heading, phase: label) : heading
    }

    public var openLabel: String {
        let end = spokenSummary.hasSuffix("…") ? "" : "."
        return Strings.Download.Bar.Open.label(summary: spokenSummary + end)
    }

    private static func named(_ items: [ShownDownload]) -> ShownDownload? {
        let running = items.filter(\.phase.isRunning)
        guard running.count == 1, running[0].names.title != nil else { return nil }
        return running[0]
    }

    private static func leastPhase(_ items: [ShownDownload]) -> Phase {
        let least = items.map(\.phase).min { $0.rank < $1.rank } ?? .done
        if least.isRunning { return least }
        return items.contains(where: \.phase.isFailed) ? .failed : .done
    }

    private static func heading(_ items: [ShownDownload], isPart: Bool) -> String {
        let failed = items.filter(\.phase.isFailed).count
        if failed == items.count { return Strings.Download.Bar.AllFailed.title(count: failed) }
        let summary = summary(running: items.filter(\.phase.isRunning), isPart: isPart)
        return failed > 0
            ? Strings.Download.Bar.AndFailed.title(summary: summary, count: failed) : summary
    }

    private static func summary(running: [ShownDownload], isPart: Bool) -> String {
        guard let first = running.first else { return Strings.Download.Bar.Done.title }
        guard running.count == 1 else {
            return isPart
                ? Strings.Download.Bar.AtLeast.title(count: running.count)
                : Strings.Download.Bar.Many.title(count: running.count)
        }
        guard let title = first.names.title else { return Strings.Download.Bar.Unnamed.title }
        return Strings.Download.Bar.One.title(title: title)
    }
}
