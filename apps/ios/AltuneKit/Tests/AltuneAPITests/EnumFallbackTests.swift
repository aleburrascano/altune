import AltuneAPI
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct EnumFallbackTests {
    private let kind = EnumRule(key: "kind", known: ["track", "album"], fallback: .use("unknown"))
    private let status = EnumRule(key: "status", known: ["ready"], fallback: .drop)

    private func apply(_ rules: [EnumRule], to json: String) throws -> [String: Any] {
        let data = EnumFallback.apply(rules, to: Data(json.utf8))
        return try #require(try JSONSerialization.jsonObject(with: data) as? [String: Any])
    }

    @Test("a value the rule does not know is replaced, deep inside lists and objects")
    func replacesDeep() throws {
        let fixed = try apply(
            [kind], to: "{\"results\":[{\"kind\":\"podcast\",\"extras\":{\"kind\":\"album\"}}]}")

        let results = try #require(fixed["results"] as? [[String: Any]])
        #expect(results.first?["kind"] as? String == "unknown")
        #expect((results.first?["extras"] as? [String: Any])?["kind"] as? String == "album")
    }

    @Test("a value the rule drops is removed, and the other fields stay")
    func dropsValue() throws {
        let fixed = try apply([status], to: "{\"status\":\"archived\",\"title\":\"x\"}")

        #expect(fixed["status"] == nil)
        #expect(fixed["title"] as? String == "x")
    }

    @Test("an object whose value the rule cannot read is removed from its parent")
    func dropsObject() throws {
        let source = EnumRule(key: "kind", known: ["library"], fallback: .dropObject)

        let fixed = try apply(
            [source], to: "{\"source\":{\"kind\":\"album\",\"name\":\"x\"},\"title\":\"x\"}")

        #expect(fixed["source"] == nil)
        #expect(fixed["title"] as? String == "x")
    }

    @Test("a rule scoped to a parent key drops the source and leaves a kind elsewhere alone")
    func scopedToParent() throws {
        let scoped = EnumRule(
            key: "kind", known: ["library"], fallback: .dropObject, parentKey: "source")

        let fixed = try apply(
            [scoped],
            to: """
                {"source":{"kind":"album"},"current_track":{"kind":"album","id":"t1"}}
                """)

        #expect(fixed["source"] == nil)
        let track = try #require(fixed["current_track"] as? [String: Any])
        #expect(track["id"] as? String == "t1")
        #expect(track["kind"] as? String == "album")
    }

    @Test("known values, numbers and nulls are left alone")
    func leavesKnownValues() throws {
        let json = "{\"kind\":\"track\",\"status\":null,\"count\":3,\"flag\":true}"

        let fixed = try apply([kind, status], to: json)

        #expect(fixed["kind"] as? String == "track")
        #expect(fixed["status"] is NSNull)
        #expect(fixed["count"] as? Int == 3)
        #expect(fixed["flag"] as? Bool == true)
    }

    @Test("a body that needs no change is returned byte for byte")
    func unchangedBytes() {
        let body = Data("{ \"kind\" : \"track\",   \"x\": 1.50 }".utf8)

        #expect(EnumFallback.apply([kind], to: body) == body)
    }

    @Test("a body that is not json is returned as it came, for the decoder to refuse")
    func notJson() {
        let body = Data("<html>oops</html>".utf8)

        #expect(EnumFallback.apply([kind], to: body) == body)
        #expect(EnumFallback.apply([kind], to: Data()) == Data())
    }

    @Test("no rules means no work")
    func noRules() {
        let body = Data("{\"kind\":\"podcast\"}".utf8)

        #expect(EnumFallback.apply([], to: body) == body)
    }
}
