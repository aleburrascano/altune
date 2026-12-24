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
