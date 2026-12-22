package struct Ownership: Equatable, Sendable {
    package let trackID: TrackID
    package let status: OwnedStatus

    package init(trackID: TrackID, status: OwnedStatus) {
        self.trackID = trackID
        self.status = status
    }
}
