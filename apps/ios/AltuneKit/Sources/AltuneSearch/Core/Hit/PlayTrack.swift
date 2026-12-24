import Foundation

public struct PlayTrack: Equatable, Sendable {
    public let trackID: TrackID
    public let title: String
    public package(set) var artist: String?
    public package(set) var artworkURL: URL?
    public package(set) var durationSeconds: Int?
    public package(set) var resultSignature: ResultSignature?
    public package(set) var searchID: SearchID?

    package init(trackID: TrackID, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.trackID = trackID
        self.title = title
        fill(&self)
    }

    package func found(in searchID: SearchID?) -> PlayTrack {
        var found = self
        found.searchID = searchID ?? self.searchID
        return found
    }
}
