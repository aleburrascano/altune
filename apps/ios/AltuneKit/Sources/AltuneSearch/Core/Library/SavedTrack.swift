package struct SavedTrack: Equatable, Sendable {
    public let id: TrackID
    package let status: OwnedStatus

    package init(id: TrackID, status: OwnedStatus) {
        self.id = id
        self.status = status
    }
}
