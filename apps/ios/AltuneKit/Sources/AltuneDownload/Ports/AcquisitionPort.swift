package protocol AcquisitionPort: Sendable {
    func retry(trackID: TrackID) async -> RetryOutcome
    func status(trackID: TrackID) async -> StatusReport
    func running() async -> RunningTracks?
}
