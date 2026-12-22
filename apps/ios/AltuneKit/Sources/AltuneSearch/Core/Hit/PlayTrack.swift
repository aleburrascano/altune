import Foundation

public struct PlayTrack: Equatable, Sendable {
    public let trackID: TrackID
    public let title: String
    public let artist: String?
    public let artworkURL: URL?
    public let durationSeconds: Int?
    package let resultSignature: ResultSignature?
    public let searchID: SearchID?

    package init(
        trackID: TrackID,
        title: String,
        artist: String?,
        artworkURL: URL?,
        durationSeconds: Int?,
        resultSignature: ResultSignature? = nil,
        searchID: SearchID? = nil
    ) {
        self.trackID = trackID
        self.title = title
        self.artist = artist
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
        self.resultSignature = resultSignature
        self.searchID = searchID
    }

    package func found(in searchID: SearchID?) -> PlayTrack {
        PlayTrack(
            trackID: trackID, title: title, artist: artist, artworkURL: artworkURL,
            durationSeconds: durationSeconds, resultSignature: resultSignature,
            searchID: searchID ?? self.searchID)
    }
}
