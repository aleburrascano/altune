import Foundation

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// Downloads a signed audio url with `URLSession`, straight to a temporary file (the audio is
/// never held in memory), then hands the file to the store. The signed url is the credential, so
/// no other header is sent.
public struct URLSessionAudioDownloader: AudioDownloader {
    private struct DeadlineReached: Error {}

    private let session: URLSession

    public init(session: URLSession = .shared) {
        self.session = session
    }

    public func fetch(
        _ url: URL,
        into store: any FileStore,
        directory: String,
        name: String,
        timeoutSeconds: Double
    ) async throws(DownloadFailure) {
        do {
            let temporary = try await transfer(url, timeoutSeconds: timeoutSeconds)
            do {
                try store.adopt(temporary, directory, name)
            } catch {
                try? FileManager.default.removeItem(at: temporary)
                throw DownloadFailure(error)
            }
        } catch let failure as DownloadFailure {
            throw failure
        } catch is DeadlineReached {
            throw DownloadFailure.timedOut
        } catch {
            throw Task.isCancelled ? .cancelled : Self.failure(of: error)
        }
    }

    /// The transfer against a deadline for the whole of it; the request's own timeout only
    /// covers a stall.
    private func transfer(_ url: URL, timeoutSeconds: Double) async throws -> URL {
        var draft = URLRequest(url: url)
        draft.timeoutInterval = timeoutSeconds
        let request = draft
        let session = session
        return try await withThrowingTaskGroup(of: URL.self) { group in
            group.addTask {
                let (file, response) = try await Self.streamedToFileOrReadWhole(
                    request, with: session)
                guard let http = response as? HTTPURLResponse else {
                    try? FileManager.default.removeItem(at: file)
                    throw DownloadFailure.transport
                }
                guard (200..<300).contains(http.statusCode) else {
                    try? FileManager.default.removeItem(at: file)
                    throw DownloadFailure.status(http.statusCode)
                }
                return file
            }
            group.addTask {
                try await Task.sleep(for: .seconds(timeoutSeconds))
                throw DeadlineReached()
            }
            defer { group.cancelAll() }
            guard let first = try await group.next() else { throw DownloadFailure.transport }
            return first
        }
    }

    /// On Apple platforms the system streams the body to a file. The Linux Foundation (where the
    /// package is built and tested) traps in `download(for:)` under a stubbed `URLProtocol`, so
    /// there the body is read whole and written out; the app never runs that branch.
    private static func streamedToFileOrReadWhole(
        _ request: URLRequest, with session: URLSession
    ) async throws -> (URL, URLResponse) {
        #if canImport(FoundationNetworking)
            let (data, response) = try await session.data(for: request)
            let file = FileManager.default.temporaryDirectory
                .appendingPathComponent("altune-download-\(UUID().uuidString)")
            try data.write(to: file)
            return (file, response)
        #else
            return try await session.download(for: request)
        #endif
    }

    private static func failure(of error: any Error) -> DownloadFailure {
        guard let urlError = error as? URLError else { return .transport }
        switch urlError.code {
        case .timedOut: return .timedOut
        case .cancelled: return .cancelled
        default: return .transport
        }
    }
}

extension DownloadFailure {
    public init(_ error: FileStoreError) {
        self = error == .noSpace ? .diskFull : .ioFailure
    }
}
