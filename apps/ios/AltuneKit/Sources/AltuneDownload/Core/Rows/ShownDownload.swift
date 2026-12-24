import AltuneStrings

public enum RetryState: Equatable, Sendable {
    case offered
    case waiting
    case none
}

public struct ShownDownload: Equatable, Identifiable, Sendable {
    public let trackID: TrackID
    private let row: Row

    package init(trackID: TrackID, row: Row) {
        self.trackID = trackID
        self.row = row
    }

    public var id: TrackID { trackID }
    public var names: TrackNames { row.names }
    public var phase: Phase { row.phase }

    public var retry: RetryState {
        switch row.progress {
        case .failed(.download, let refusal): refusal?.isTrackGone == true ? .none : .offered
        case .retrying: .waiting
        case .failed(.replace, _), .running, .completed, .done: .none
        }
    }

    public var reasonText: String? {
        switch row.progress {
        case .failed(.replace, _): Strings.Download.Failure.Replace.status
        case .failed(.download(let reason), nil): reason.text
        case .failed(.download, .some), .running, .completed, .done, .retrying: nil
        }
    }

    public var refusalText: String? {
        switch row.progress {
        case .failed(.download, let refusal): refusal?.text
        case .failed(.replace, _), .running, .completed, .done, .retrying: nil
        }
    }
}

public struct DownloadsState: Equatable, Sendable {
    private static let clearFailedFrom = 2

    package static let empty = DownloadsState(items: [], isCutOff: false)

    public let items: [ShownDownload]
    public let isInterrupted: Bool
    private let hasMore: Bool

    package init(items: [ShownDownload], isCutOff: Bool, isPart: Bool = false) {
        let isAnyRunning = items.contains(where: \.phase.isRunning)
        self.items = items
        self.isInterrupted = isCutOff && isAnyRunning
        self.hasMore = isPart && isAnyRunning
    }

    public var bar: BarDisplay? { BarDisplay(items, isPart: hasMore) }

    public var moreText: String? {
        hasMore ? Strings.Download.List.More.status(count: items.count) : nil
    }

    public var runningText: String {
        let count = items.filter(\.phase.isRunning).count
        if count == 0 { return Strings.Download.List.Idle.status }
        return hasMore
            ? Strings.Download.List.RunningAtLeast.count(count: count)
            : Strings.Download.List.Running.count(count: count)
    }

    public var offersClearFailed: Bool {
        items.filter { $0.phase == .failed }.count >= Self.clearFailedFrom
    }

    public func announcements(since older: DownloadsState) -> [String] {
        let refusals = items.filter { $0.refusalText != nil && !older.items.contains($0) }
            .compactMap(\.refusalText)
        let isNewlyInterrupted = isInterrupted && !older.isInterrupted
        return refusals + (isNewlyInterrupted ? [Strings.Download.Bar.Interrupted.status] : [])
    }
}

extension LifecycleState {
    package var shown: [ShownDownload] {
        tracks.compactMap { track in
            track.state.row.map { ShownDownload(trackID: track.id, row: $0) }
        }
    }
}
