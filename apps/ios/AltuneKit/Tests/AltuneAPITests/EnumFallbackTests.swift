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

    @Test("a rule scoped to a parent wins there over the key's rule for every other parent")
    func scopedRuleWinsUnderItsParent() throws {
        let section = EnumRule(
            key: "kind", known: ["albums"], fallback: .dropObject, parentKey: "sections")

        let fixed = try apply(
            [kind, section],
            to: """
                {"sections":[{"kind":"mixtapes","items":[]},{"kind":"albums","items":[]}]}
                """)

        let sections = try #require(fixed["sections"] as? [[String: Any]])
        #expect(sections.count == 1)
        #expect(sections.first?["kind"] as? String == "albums")
    }

    @Test("the key's rule still reads a value under any parent the scoped rule does not name")
    func keyRuleReadsOtherParents() throws {
        let section = EnumRule(
            key: "kind", known: ["albums"], fallback: .dropObject, parentKey: "sections")

        let fixed = try apply(
            [section, kind],
            to: """
                {"sections":[{"kind":"albums","items":[{"kind":"podcast","title":"x"}]}]}
                """)

        let sections = try #require(fixed["sections"] as? [[String: Any]])
        let items = try #require(sections.first?["items"] as? [[String: Any]])
        #expect(sections.first?["kind"] as? String == "albums")
        #expect(items.first?["kind"] as? String == "unknown")
        #expect(items.first?["title"] as? String == "x")
    }

    @Test("a value the rule drops is left out of a list of values, and the known ones stay")
    func dropsValueInList() throws {
        let partial = EnumRule(key: "partial", known: ["albums", "eps"], fallback: .drop)

        let fixed = try apply([partial], to: "{\"partial\":[\"eps\",\"mixtapes\",\"albums\"]}")

        #expect(fixed["partial"] as? [String] == ["eps", "albums"])
    }

    @Test("a value the rule replaces is replaced inside a list of values, in its place")
    func replacesValueInList() throws {
        let fixed = try apply([kind], to: "{\"kind\":[\"album\",\"podcast\",\"track\"]}")

        #expect(fixed["kind"] as? [String] == ["album", "unknown", "track"])
    }

    @Test("the objects in a list under a ruled key are still read by their own rules")
    func readsObjectsInRuledList() throws {
        let fixed = try apply(
            [kind, status],
            to: "{\"kind\":[\"podcast\",{\"status\":\"gone\",\"id\":\"a\"}]}")

        let list = try #require(fixed["kind"] as? [Any])
        #expect(list.first as? String == "unknown")
        let object = try #require(list.last as? [String: Any])
        #expect(object["status"] == nil)
        #expect(object["id"] as? String == "a")
    }

    @Test("an object whose list of values holds one the rule cannot read is removed")
    func dropsObjectForValueInList() throws {
        let tags = EnumRule(key: "tags", known: ["live"], fallback: .dropObject)

        let fixed = try apply(
            [tags],
            to: """
                {"items":[{"tags":["live","bootleg"],"id":"a"},{"tags":["live"],"id":"b"}]}
                """)

        let items = try #require(fixed["items"] as? [[String: Any]])
        #expect(items.map { $0["id"] as? String } == ["b"])
    }

    @Test("the rule picked for a key is the one scoped to its parent, else the unscoped one")
    func picksRuleByParent() {
        let section = EnumRule(
            key: "kind", known: ["albums"], fallback: .dropObject, parentKey: "sections")
        let rules = [kind, section, status]

        let underSections = EnumFallback.rule(for: "kind", under: "sections", in: rules)
        let underItems = EnumFallback.rule(for: "kind", under: "items", in: rules)
        let atTop = EnumFallback.rule(for: "kind", under: nil, in: rules)

        #expect(underSections?.known == ["albums"])
        #expect(underSections?.parentKey == "sections")
        #expect(underItems?.known == ["track", "album"])
        #expect(underItems?.parentKey == nil)
        #expect(atTop?.known == ["track", "album"])
        #expect(EnumFallback.rule(for: "kind", under: "items", in: [section]) == nil)
        #expect(EnumFallback.rule(for: "title", under: nil, in: rules) == nil)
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
