public enum RetryAnswer: Equatable, Sendable {
    case started
    case refused(why: String)
}

public protocol LibraryDownloads: Sendable {
    func retry(trackID: String) async -> RetryAnswer
}
