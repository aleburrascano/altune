import AltuneDownload

extension Phase: Decodable {}
extension InFlightPhase: Decodable {}
extension ErrorReason: Decodable {}

extension TrackID: ExpressibleByStringLiteral {
    public init(stringLiteral value: String) {
        self.init(value)
    }
}

extension EventID: ExpressibleByStringLiteral {
    public init(stringLiteral value: String) {
        self.init(value)
    }
}

struct UnreadableCase: Error {
    let what: String
}

struct NamesShape: Decodable {
    let title: String?
    let artist: String?

    var parsed: TrackNames {
        TrackNames(title: title, artist: artist)
    }
}

enum StatusShape: String, Decodable {
    case pending
    case ready
    case failed
}

struct EntryShape: Decodable {
    let trackId: String
    let phase: Phase
    let title: String?
    let artist: String?

    func shown(status: StatusShape? = nil) -> ShownDownload {
        ShownDownload(trackID: TrackID(trackId), row: row(status: status))
    }

    func row(status: StatusShape?) -> Row {
        let error = status == .ready ? RowError.replace : .download(.unknown)
        let hasAudio = status == .ready
        let progress: Row.Progress =
            switch phase {
            case .finding: .running(.finding, hasAudio: hasAudio)
            case .downloading: .running(.downloading, hasAudio: hasAudio)
            case .finishing: hasAudio ? .completed : .running(.finishing, hasAudio: false)
            case .done: .done
            case .failed: .failed(error, refusal: nil)
            case .retrying: .retrying(error)
            }
        return Row(names: TrackNames(title: title, artist: artist), progress: progress)
    }
}

struct StateShape: Decodable {
    let entries: [String: EntryShape]
    let statuses: [String: StatusShape]

    var parsed: LifecycleState {
        let left = statuses.filter { $0.value != .pending && entries[$0.key] == nil }
        let past = left.map { id, status in
            LifecycleState.Track(
                id: TrackID(id), state: .left(ended: status == .ready ? .ready : .failed))
        }
        let rows = entries.sorted { $0.key < $1.key }.map { id, entry in
            LifecycleState.Track(id: TrackID(id), state: .row(entry.row(status: statuses[id])))
        }
        return LifecycleState(tracks: past + rows)
    }
}

extension LifecycleState {
    var byIDWithoutRefusals: [TrackID: TrackState] {
        Dictionary(uniqueKeysWithValues: tracks.map { ($0.id, $0.state.withoutRefusal) })
    }
}

extension TrackState {
    fileprivate var withoutRefusal: TrackState {
        guard let row, case .failed(let error, _) = row.progress else { return self }
        return .row(Row(names: row.names, progress: .failed(error, refusal: nil)))
    }
}

struct EventShape: Decodable {
    enum Kind: String, Decodable {
        case started, progressed, completed, failed, replaceFailed, deleted
        case retrySent, retried, retryRefused
        case dismissed, failedCleared, timer, signedOut
    }

    enum CodingKeys: String, CodingKey {
        case type, trackId, phase, names, attempt
    }

    let event: LifecycleEvent

    init(from decoder: any Decoder) throws {
        let fields = try decoder.container(keyedBy: CodingKeys.self)
        let kind = try fields.decode(Kind.self, forKey: .type)
        if kind == .signedOut || kind == .failedCleared {
            event = kind == .signedOut ? .signedOut : .failedCleared
            return
        }
        let id = TrackID(try fields.decode(String.self, forKey: .trackId))
        let attempt = Attempt(try fields.decodeIfPresent(Int.self, forKey: .attempt))
        event =
            try Self.news(kind, fields).map { .news(id, $0, attempt: attempt) }
            ?? Self.other(kind, id)
    }

    private static func news(
        _ kind: Kind, _ fields: KeyedDecodingContainer<CodingKeys>
    ) throws -> TrackNews? {
        switch kind {
        case .started:
            .started(try fields.decode(NamesShape.self, forKey: .names).parsed)
        case .progressed:
            .progressed(
                try fields.decode(InFlightPhase.self, forKey: .phase),
                try fields.decode(NamesShape.self, forKey: .names).parsed)
        case .completed: .completed
        case .failed: .failed(.unknown)
        case .replaceFailed: .replaceFailed
        case .deleted: .deleted
        case .retrySent, .retried, .retryRefused, .dismissed, .failedCleared, .timer, .signedOut:
            nil
        }
    }

    private static func other(_ kind: Kind, _ id: TrackID) throws -> LifecycleEvent {
        switch kind {
        case .retrySent: .retry(id, .sent)
        case .retried: .retry(id, .accepted)
        case .retryRefused: .retry(id, .refused(.unknown))
        case .dismissed: .dismissed(id)
        case .timer: .timeUp(id)
        case .started, .progressed, .completed, .failed, .replaceFailed, .deleted,
            .failedCleared, .signedOut:
            throw UnreadableCase(what: kind.rawValue)
        }
    }
}

struct CommandShape: Decodable {
    enum Kind: String, Decodable {
        case start, stop, stopAll
    }

    enum CodingKeys: String, CodingKey {
        case kind, trackId
        case milliseconds = "ms"
    }

    let command: TimerCommand

    init(from decoder: any Decoder) throws {
        let fields = try decoder.container(keyedBy: CodingKeys.self)
        switch try fields.decode(Kind.self, forKey: .kind) {
        case .start:
            command = .start(
                TrackID(try fields.decode(String.self, forKey: .trackId)),
                milliseconds: try fields.decode(Int.self, forKey: .milliseconds))
        case .stop: command = .stop(TrackID(try fields.decode(String.self, forKey: .trackId)))
        case .stopAll: command = .stopAll
        }
    }
}

enum RefusalShape: String, Decodable {
    case alreadyRunning = "already-running"
    case notFailed = "not-failed"
    case coolingDown = "cooling-down"
    case rateLimited = "rate-limited"
    case paused
    case unavailable
    case notFound = "not-found"
    case signedOut = "signed-out"
    case offline
    case timeout
    case server
    case unknown

    var parsed: RetryRefusal {
        switch self {
        case .alreadyRunning: .alreadyRunning
        case .notFailed: .notFailed
        case .coolingDown: .coolingDown
        case .rateLimited: .rateLimited
        case .paused: .paused
        case .unavailable: .unavailable
        case .notFound: .notFound
        case .signedOut: .signedOut
        case .offline: .offline
        case .timeout: .timeout
        case .server: .server
        case .unknown: .unknown
        }
    }
}
