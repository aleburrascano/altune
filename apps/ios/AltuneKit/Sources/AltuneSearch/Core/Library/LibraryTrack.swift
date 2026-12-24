package struct LibraryTrack: Equatable, Sendable {
    public let id: TrackID
    let title: String
    package var artist: String = ""
    package var album: String?
    package var durationSeconds: Int?
    package var status: OwnedStatus = .unknown

    package init(id: TrackID, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.id = id
        self.title = title
        fill(&self)
    }
}
