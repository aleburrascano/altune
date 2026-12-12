import AltuneLibrary
import AltuneTelemetry

public enum SettingsEvents {
    public static func historyCleared<Start: HistoryClearFinishedStarts>(
        _ journey: Journey<Start>,
        report: MaintenanceReport?
    ) -> ClientEvent? {
        guard let report else { return nil }
        switch report {
        case .failed(let cause):
            return ClientEvent.endHistoryClearFinished(
                journey: journey, outcome: .failed, failureCause: failure(cause))
        case .cleared, .backfilled:
            return ClientEvent.endHistoryClearFinished(journey: journey, outcome: .cleared)
        }
    }

    public static func backfilled<Start: BackfillFinishedStarts>(
        _ journey: Journey<Start>,
        report: MaintenanceReport?
    ) -> ClientEvent? {
        guard let report else { return nil }
        switch report {
        case .backfilled(let updated, let scanned):
            return ClientEvent.endBackfillFinished(
                journey: journey, outcome: .done, updated: updated, scanned: scanned)
        case .failed, .cleared:
            return ClientEvent.endBackfillFinished(journey: journey, outcome: .failed)
        }
    }

    public static func downloadsRemoved<Start: RemoveResultShownStarts>(
        _ journey: Journey<Start>,
        matchesUsage: Bool
    ) -> ClientEvent? {
        ClientEvent.endRemoveResultShown(journey: journey, resultMatchesUsage: matchesUsage)
    }

    private static func failure(
        _ cause: MaintenanceFailureCause
    ) -> EventHistoryClearFinishedFailureCause {
        switch cause {
        case .network: return .network
        case .server: return .server
        case .sessionExpired: return .sessionExpired
        }
    }
}
