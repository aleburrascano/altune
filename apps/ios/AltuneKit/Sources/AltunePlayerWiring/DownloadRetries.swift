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
        .started
    }
}

public struct LibraryRetries: LibraryDownloads {
    private let downloads: DownloadsService

    public init(downloads: DownloadsService) {
        self.downloads = downloads
    }

    @MainActor
    public func retry(trackID: String) async -> AltuneLibrary.RetryAnswer {
        .started
    }
}
