import AltuneSearch
import AltuneShared
import Foundation
import HTTPTypes
import OpenAPIRuntime

struct FixedTokens: AccessTokenSource {
    let token: String?

    func accessToken() async -> String? {
        token
    }
}

final class StubTransport: ClientTransport, @unchecked Sendable {
    struct Sent: Equatable {
        let method: String
        let path: String
        let query: [String: String]
        let body: String
        let authorization: String?
    }

    enum Reply {
        case json(Int, String)
        case failure(any Error)
    }

    private let lock = NSLock()
    private var sent: [Sent] = []
    private let reply: @Sendable (Sent) -> Reply

    init(_ reply: @escaping @Sendable (Sent) -> Reply) {
        self.reply = reply
    }

    convenience init(status: Int = 200, json: String) {
        self.init { _ in .json(status, json) }
    }

    convenience init(failing error: any Error) {
        self.init { _ in .failure(error) }
    }

    var requests: [Sent] {
        lock.withLock { sent }
    }

    func send(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var data = Data()
        if let body { data = try await Data(collecting: body, upTo: 1 << 20) }
        let target = URLComponents(string: request.path ?? "")
        let query = (target?.queryItems ?? []).reduce(into: [String: String]()) {
            $0[$1.name] = $1.value ?? ""
        }
        let record = Sent(
            method: request.method.rawValue,
            path: target?.percentEncodedPath ?? "",
            query: query,
            body: String(bytes: data, encoding: .utf8) ?? "",
            authorization: request.headerFields[.authorization]
        )
        lock.withLock { sent.append(record) }
        switch reply(record) {
        case .failure(let error):
            throw error
        case .json(let status, let json):
            var headers = HTTPFields()
            headers[.contentType] = "application/json"
            let payload = json.isEmpty ? nil : HTTPBody(json)
            return (HTTPResponse(status: .init(code: status), headerFields: headers), payload)
        }
    }
}

enum Json {
    static func hit(
        kind: String = "track",
        title: String = "One More Time",
        provider: String = "deezer",
        id: String = "9",
        extras: String = ""
    ) -> String {
        """
        {"kind":"\(kind)","title":"\(title)","subtitle":"Daft Punk","confidence":"high",
         "result_signature":"sig","favorite_key":"fav-\(id)","identity_key":"identity-\(id)",
         "image_url":"https://img.altune.test/\(id).jpg",
         "sources":[{"provider":"\(provider)","external_id":"\(id)","url":"https://x.test/\(id)"}],
         "extras":{\(extras)}}
        """
    }

    static func page(
        _ results: [String],
        sections: [String] = [],
        top: String? = nil,
        hasMore: Bool = false,
        offset: Int = 0
    ) -> String {
        """
        {"query":"daft","query_norm":"daft","search_id":"s1","results":[\(results.joined(separator: ","))],
         "sections":[\(sections.joined(separator: ","))],"providers":[],"partial":false,
         "cache":{"hit":false,"fetched_at":null},"total":\(results.count),"offset":\(offset),
         "has_more":\(hasMore)\(top.map { ",\"top_result\":\($0)" } ?? "")}
        """
    }

    static func section(kind: String, items: [String], hasMore: Bool = false) -> String {
        "{\"kind\":\"\(kind)\",\"has_more\":\(hasMore),\"items\":[\(items.joined(separator: ","))]}"
    }

    static func content(status: String = "ok", items: [String]) -> String {
        """
        {"provider_name":"deezer","status":"\(status)","partial":false,
         "items":[\(items.joined(separator: ","))]}
        """
    }

    static func track(status: String = "ready", id: String = "u1") -> String {
        """
        {"id":"\(id)","title":"Song","artist":"Daft Punk","identity_key":"k","album":null,
         "duration_seconds":245.5,"added_at":"2026-01-01T00:00:00Z","acquisition_status":"\(status)",
         "artwork_url":null}
        """
    }

    static func musicBrainz(year: Int, hasContent: Bool = true) -> String {
        """
        {"mbid":"mb-1","genres":[],"year":\(year),"rating":0,"rating_votes":0,"primary_type":"",
         "secondary_types":[],"external_ids":null,"artwork_url":"","has_content":\(hasContent),
         "degraded":false}
        """
    }

    static func deezer(guests: [String], hasContent: Bool = true) -> String {
        let names = guests.map { "{\"name\":\"\($0)\",\"role\":\"featured\"}" }.joined(
            separator: ",")
        return """
            {"bpm":0,"gain":0,"explicit":false,"label":"","genres":[],"upc":"","record_type":"",
             "featured_artists":[\(names)],"has_content":\(hasContent),"degraded":false}
            """
    }

    static func unreleased(identity: String = "leak-1", artist: Bool = false) -> String {
        let artistField =
            artist
            ? ",\"artist\":{\"provider\":\"genius\",\"external_id\":\"7\",\"name\":\"Daft Punk\"}"
            : ""
        return """
            {"genius_id":null,"title":"Leak","cover_url":null,"genius_url":null,
             "release_date":"2027-01-01","has_media":null,"quality":"Lossless","quality_rank":0,
             "tracker_key":null,"off_streaming":true,"audio_links":[],"extras":{},
             "best_version_title":"Leak","identity_key":"\(identity)",
             "open_url":"https://open.test/leak","open_host":"open.test",
             "versions":[{"title":"v1","extras":{}},
                         {"title":"v2","label":"Snippet","quality":"Low","extras":{}}]\(artistField)}
            """
    }
}
