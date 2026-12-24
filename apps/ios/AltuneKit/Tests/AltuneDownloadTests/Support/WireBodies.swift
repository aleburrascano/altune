import AltuneAPI
import Foundation

enum WireBody {
    typealias Schema = Components.Schemas

    static func status(
        _ status: Schema.AcquisitionStatusName,
        _ fill: (inout Schema.TrackStatusResponse) -> Void = { _ in }
    ) -> Schema.TrackStatusResponse {
        var body = Schema.TrackStatusResponse(acquisitionStatus: status, id: "t1")
        fill(&body)
        return body
    }

    static func facts(
        _ fill: (inout Schema.AcquisitionFactsResponse) -> Void
    ) -> Schema.AcquisitionFactsResponse {
        var facts = Schema.AcquisitionFactsResponse(
            completedAt: Date(timeIntervalSince1970: 1_767_225_600), elapsedMs: 1_200)
        fill(&facts)
        return facts
    }

    static func problem(status: Int, code: Schema.Problem.CodePayload) -> Schema.Problem {
        Schema.Problem(code: code, detail: "no", status: status, title: "no", _type: "about:blank")
    }

    static func encoded(_ value: some Encodable) -> String {
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        encoder.outputFormatting = .sortedKeys
        guard let data = try? encoder.encode(value) else { return "" }
        return String(bytes: data, encoding: .utf8) ?? ""
    }
}
