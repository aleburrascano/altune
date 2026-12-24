import AltuneLibrary
import AltuneTestSupport

public actor FakeLibraryDownloads: LibraryDownloads {
    public typealias Reply = @Sendable (String) async -> RetryAnswer

    public let log = CallLog<String>()

    private var reply: Reply = { _ in .started }

    public init() {}

    public func onRetry(_ reply: @escaping Reply) { self.reply = reply }

    public func retry(trackID: String) async -> RetryAnswer {
        await log.record(trackID)
        return await reply(trackID)
    }
}
