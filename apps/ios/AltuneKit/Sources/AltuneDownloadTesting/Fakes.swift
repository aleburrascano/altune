import AltuneDownload
import AltuneShared

struct FrozenTimers: Timers {
    @MainActor
    func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        Self.cancelNothing
    }

    @MainActor private static func cancelNothing() {}
}

struct SilentStreamOpener: StreamOpener {
    func open(_ request: StreamRequest) async throws(RequestFailure) -> StreamOpening {
        .open(chunks: AsyncThrowingStream<String, any Error> { _ in })
    }
}

package struct ScriptedAcquisition: AcquisitionPort {
    private let outcome: RetryOutcome
    private let report: StatusReport
    private let list: [ListedTrack]?

    package init(
        outcome: RetryOutcome, report: StatusReport = .pending, list: [ListedTrack]? = []
    ) {
        self.outcome = outcome
        self.report = report
        self.list = list
    }

    package func retry(trackID: TrackID) async -> RetryOutcome {
        outcome
    }

    package func status(trackID: TrackID) async -> StatusReport {
        report
    }

    package func running() async -> RunningTracks? {
        list.map { RunningTracks(tracks: $0) }
    }
}
