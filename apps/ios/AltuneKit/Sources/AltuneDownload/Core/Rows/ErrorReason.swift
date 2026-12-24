import AltuneStrings

public enum ErrorReason: String, Equatable, Sendable {
    case noMatchFound = "no_match_found"
    case noConfidentMatch = "no_confident_match"
    case sourceUnavailable = "source_unavailable"
    case downloadFailed = "download_failed"
    case storageFailed = "storage_failed"
    case acquisitionCancelled = "acquisition_cancelled"
    case acquisitionRefused = "acquisition_refused"
    case unknown

    private static let detailSeparator = ": "

    package init(sent: String?) {
        let name = sent?.split(
            separator: Self.detailSeparator, maxSplits: 1, omittingEmptySubsequences: false
        ).first
        self = name.flatMap { ErrorReason(rawValue: String($0)) } ?? .unknown
    }

    package var text: String {
        switch self {
        case .noMatchFound, .noConfidentMatch: Strings.Download.Failure.NoMatch.status
        case .sourceUnavailable: Strings.Download.Failure.SourceUnavailable.status
        case .downloadFailed: Strings.Download.Failure.DownloadFailed.status
        case .storageFailed: Strings.Download.Failure.StorageFailed.status
        case .acquisitionCancelled: Strings.Download.Failure.Cancelled.status
        case .acquisitionRefused: Strings.Download.Failure.Refused.status
        case .unknown: Strings.Download.Failure.Generic.status
        }
    }
}
