@MainActor
public final class DownloadsService {
    package struct Dependencies: Sendable {
        let stream: EventStream.Dependencies
        let acquisition: any AcquisitionPort
        let hooks: DownloadHooks
        let warn: @MainActor @Sendable (String) -> Void

        package init(
            stream: EventStream.Dependencies,
            acquisition: any AcquisitionPort,
            hooks: DownloadHooks,
            warn: @escaping @MainActor @Sendable (String) -> Void
        ) {
            self.stream = stream
            self.acquisition = acquisition
            self.hooks = hooks
            self.warn = warn
        }
    }

    private enum Following {
        case signedOut
        case following(Session)
        case paused(Session)

        var session: Session? {
            switch self {
            case .signedOut: nil
            case .following(let session), .paused(let session): session
            }
        }
    }

    package let store: DownloadsStore
    private let deps: Dependencies
    private var following = Following.signedOut

    package init(_ deps: Dependencies) {
        self.deps = deps
        store = DownloadsStore(timers: deps.stream.timers)
    }

    public var state: DownloadsState { store.state }

    public func connect() {
        guard case .signedOut = following else { return }
        let session = Session(deps, store: store)
        following = .following(session)
        session.start()
    }

    public func pause() {
        guard case .following(let session) = following else { return }
        following = .paused(session)
        session.pause()
    }

    public func resume() {
        switch following {
        case .signedOut: connect()
        case .following: break
        case .paused(let session):
            following = .following(session)
            session.resume()
        }
    }

    public func disconnect() {
        following.session?.end()
        following = .signedOut
        store.send(.signedOut)
        store.setCutOff(false)
        store.setPart(false)
    }

    @discardableResult
    public func retry(_ trackID: TrackID) async -> RetryOutcome {
        guard let session = following.session else { return .refused(.signedOut) }
        return await session.retry(trackID)
    }

    public func dismiss(_ trackID: TrackID) {
        store.send(.dismissed(trackID))
    }

    public func clearFailed() {
        store.send(.failedCleared)
    }
}
