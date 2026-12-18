import Foundation

public struct PlayTrack: Equatable, Sendable {
    public let trackID: String
    public let title: String
    public let artist: String?
    public let artworkURL: URL?
    public let durationSeconds: Int?
    public let resultSignature: String?
    public let searchID: String?

    package init(
        trackID: String,
        title: String,
        artist: String?,
        artworkURL: URL?,
        durationSeconds: Int?,
        resultSignature: String? = nil,
        searchID: String? = nil
    ) {
        self.trackID = trackID
        self.title = title
        self.artist = artist
        self.artworkURL = artworkURL
        self.durationSeconds = durationSeconds
        self.resultSignature = resultSignature
        self.searchID = searchID
    }

    func found(in searchID: String?) -> PlayTrack {
        PlayTrack(
            trackID: trackID, title: title, artist: artist, artworkURL: artworkURL,
            durationSeconds: durationSeconds, resultSignature: resultSignature,
            searchID: searchID ?? self.searchID)
    }
}
