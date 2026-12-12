import AltuneTelemetry

extension AuthService {
    func reportRefresh(
        _ read: SessionRead,
        journey: Journey<RefreshStartedStart>,
        requestMs: Int,
        persistMs: Int,
        trigger: RefreshTrigger
    ) {
        guard case .signedIn = read else {
            if case .unavailable(let failure) = read { reportRefreshFailure(failure, read: read) }
            return
        }
        telemetry.record(
            ClientEvent.endRefreshDone(
                journey: journey, refreshRequestMs: requestMs, persistSessionMs: persistMs,
                trigger: trigger.event))
    }

    func reportRefreshFailure(_ failure: AuthFailure, read: SessionRead) {
        let transient = !failure.endsSession
        let failed = telemetry.begin {
            ClientEvent.beginRefreshFailed(env: $0, transientFailure: transient)
        }
        var kept = false
        if case .signedIn = read { kept = true }
        if case .unavailable = read { kept = true }
        telemetry.record(ClientEvent.endSessionState(journey: failed, sessionKept: kept))
    }
}
