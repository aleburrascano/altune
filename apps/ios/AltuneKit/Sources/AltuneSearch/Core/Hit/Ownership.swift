package struct Ownership: Equatable, Sendable {
    public let trackID: TrackID
    public let status: OwnedStatus

    package init(trackID: TrackID, status: OwnedStatus) {
        self.trackID = trackID
        self.status = status
    }
}
