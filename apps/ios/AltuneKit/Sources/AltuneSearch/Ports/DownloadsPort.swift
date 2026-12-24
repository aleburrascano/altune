public enum RetryAnswer: Equatable, Sendable {
    case started
    case refused(why: String)

    package var refusal: String? {
        switch self {
        case .started: nil
        case .refused(let why): why
        }
    }
}

public protocol DownloadsPort: Sendable {
    func retry(_ trackID: TrackID, _ writing: Writing) async -> RetryAnswer
}
