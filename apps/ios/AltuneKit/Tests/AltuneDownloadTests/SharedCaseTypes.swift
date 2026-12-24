import AltuneDownload
import AltuneShared

struct CaseFile<Case: Decodable>: Decodable {
    let cases: [Case]
}

struct StreamCaseFile: Decodable {
    let reconnectDelay: [DelayCase]
    let retryAfter: [RetryAfterCase]
}

struct DelayCase: Decodable {
    let name: String
    let attempt: Int
    let minimumMs: Double
    let random: Double
    let expectMs: Double
}

struct RetryAfterCase: Decodable {
    let name: String
    let header: String?
    let nowMs: Double
    let expectMs: Double
}

struct FrameCase: Decodable {
    struct Expect: Decodable {
        let blocks: [BlockShape]
        let remainder: String
        let lastEventId: String
    }

    let name: String
    let buffer: String
    let chunk: String
    let lastEventId: String
    let expect: Expect
}

struct BlockShape: Decodable {
    struct Frame: Decodable {
        let id: String
        let event: String
        let data: [String: JSONValue]
    }

    let kind: String
    let frame: Frame?
    let id: String?
    let event: String?
    let length: Int?

    var parsed: ParsedBlock {
        if let frame {
            return .frame(ServerFrame(id: frame.id, event: frame.event, data: frame.data))
        }
        return .malformed(id: id ?? "", event: event ?? "", length: length ?? -1)
    }
}

struct FrameShape: Decodable {
    let id: String
    let event: String
    let data: [String: JSONValue]

    var parsed: ServerFrame {
        ServerFrame(id: id, event: event, data: data)
    }
}

struct MetaShape: Decodable {
    let title: String?
    let artist: String?

    var parsed: Meta {
        Meta(title: title, artist: artist)
    }
}

struct EntryShape: Decodable {
    let trackId: String
    let phase: String
    let title: String?
    let artist: String?

    var parsed: DownloadEntry {
        DownloadEntry(
            trackID: trackId, phase: Phase(rawValue: phase) ?? .failed, title: title,
            artist: artist)
    }
}

extension DownloadEntry {
    var withoutRefusal: DownloadEntry {
        DownloadEntry(trackID: trackID, phase: phase, title: title, artist: artist)
    }
}

struct StateShape: Decodable {
    let entries: [String: EntryShape]
    let statuses: [String: String]

    var parsed: LifecycleState {
        LifecycleState(
            entries: entries.mapValues(\.parsed),
            statuses: statuses.compactMapValues { TrackStatus(rawValue: $0) }
        )
    }
}

struct EventShape: Decodable {
    let type: String
    let trackId: String?
    let phase: String?
    let timer: String?
    let meta: MetaShape?

    var parsed: LifecycleEvent {
        let id = trackId ?? ""
        switch type {
        case "started": return .started(trackID: id, meta: meta?.parsed ?? .none)
        case "progressed":
            return .progressed(
                trackID: id, phase: Phase(rawValue: phase ?? "") ?? .failed,
                meta: meta?.parsed ?? .none)
        case "completed": return .completed(trackID: id)
        case "failed": return .failed(trackID: id)
        case "replaceFailed": return .replaceFailed(trackID: id)
        case "deleted": return .deleted(trackID: id)
        case "retrySent": return .retrySent(trackID: id)
        case "retried": return .retried(trackID: id)
        case "retryRefused": return .retryRefused(trackID: id, refusal: .unknown)
        case "dismissed": return .dismissed(trackID: id)
        case "failedCleared": return .failedCleared
        case "timer": return .timer(trackID: id, kind: timer == "dwell" ? .dwell : .hold)
        case "signedOut": return .signedOut
        default: preconditionFailure("unknown event type \(type) in a shared case")
        }
    }
}

struct CommandShape: Decodable {
    let kind: String
    let trackId: String?
    let timer: String?
    let milliseconds: Int?

    enum CodingKeys: String, CodingKey {
        case kind, trackId, timer
        case milliseconds = "ms"
    }

    var parsed: TimerCommand {
        switch kind {
        case "start":
            return .start(
                trackID: trackId ?? "", timer: timer == "dwell" ? .dwell : .hold,
                milliseconds: milliseconds ?? -1)
        case "clear": return .clear(trackID: trackId ?? "")
        case "clearAll": return .clearAll
        default: preconditionFailure("unknown command kind \(kind) in a shared case")
        }
    }
}

struct GenerateShape: Decodable {
    let type: String
    let prefix: String
    let count: Int
}

struct LifecycleCase: Decodable {
    struct Expect: Decodable {
        let dropped: Bool?
        let state: StateShape?
        let commands: [CommandShape]?
        let statusCount: Int?
        let statusesInclude: [String: String]?
        let statusesAbsent: [String]?
        let entryCount: Int?
        let entriesInclude: [String: String]?
        let entriesAbsent: [String]?
    }

    let name: String
    let state: StateShape?
    let events: [EventShape]?
    let generate: GenerateShape?
    let expect: Expect
}

struct RefusalCase: Decodable {
    let name: String
    let refusal: String
    let events: [EventShape]
    let offersRetry: Bool

    var parsedRefusal: RetryRefusal {
        switch refusal {
        case "already-running": return .alreadyRunning
        case "not-failed": return .notFailed
        case "cooling-down": return .coolingDown
        case "rate-limited": return .rateLimited
        case "paused": return .paused
        case "unavailable": return .unavailable
        case "not-found": return .notFound
        case "signed-out": return .signedOut
        case "offline": return .offline
        case "timeout": return .timeout
        case "server": return .server
        case "unknown": return .unknown
        default: preconditionFailure("unknown refusal \(refusal) in a shared case")
        }
    }
}

struct BarCase: Decodable {
    struct Expect: Decodable {
        let phase: String
        let activeIndex: Int
        let count: Int
        let heading: String
        let label: String
    }

    let name: String
    let entries: [EntryShape]
    let expect: Expect
}

struct SignalCase: Decodable {
    struct Expect: Decodable {
        let recognised: Bool
        let lifecycle: EventShape?
        let libraryChanged: Bool
    }

    let name: String
    let frame: FrameShape
    let expect: Expect
}
