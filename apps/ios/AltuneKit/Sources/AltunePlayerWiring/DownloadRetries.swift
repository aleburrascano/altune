import AltuneDownload
import AltuneLibrary
import AltuneSearch

public struct SearchRetries: DownloadsPort {
    private let downloads: DownloadsService

    public init(downloads: DownloadsService) {
        self.downloads = downloads
    }

    @MainActor
    public func retry(
        _ trackID: AltuneSearch.TrackID, _ writing: Writing
    ) async -> AltuneSearch.RetryAnswer {
        switch await downloads.retry(TrackID(trackID.value)) {
        case .started: .started
        case .refused(let refusal): .refused(why: refusal.text)
        }
    }
}

public struct LibraryRetries: LibraryDownloads {
    private let downloads: DownloadsService

    public init(downloads: DownloadsService) {
        self.downloads = downloads
    }

    @MainActor
    public func retry(trackID: String) async -> AltuneLibrary.RetryAnswer {
        switch await downloads.retry(TrackID(trackID)) {
        case .started: .started
        case .refused(let refusal): .refused(why: refusal.text)
        }
    }
}
