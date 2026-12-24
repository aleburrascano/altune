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

    package init(items: [ShownDownload], isCutOff: Bool, isPart: Bool = false) {
        self.items = items
        self.isInterrupted = isCutOff && items.contains(where: \.phase.isRunning)
    }

    public var bar: BarDisplay? { BarDisplay(items) }

    public var moreText: String? { nil }

    public var runningCount: Int {
        items.filter(\.phase.isRunning).count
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
