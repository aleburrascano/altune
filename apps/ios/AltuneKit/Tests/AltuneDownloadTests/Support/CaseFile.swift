import AltuneDownload
import AltuneShared

struct CaseFile<Case: Decodable>: Decodable {
    let cases: [Case]
}

struct FrameShape: Decodable {
    let id: String
    let event: String
    let data: [String: JSONValue]

    var parsed: ServerFrame {
        ServerFrame(id: id, event: event, data: data)
    }
}
