package struct Ownership: Equatable, Sendable {
    let trackID: TrackID
    let status: OwnedStatus

    package init(trackID: TrackID, status: OwnedStatus) {
        self.trackID = trackID
        self.status = status
    }
}
