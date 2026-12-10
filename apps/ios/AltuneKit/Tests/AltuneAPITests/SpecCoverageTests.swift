import AltuneAPI
import Foundation
import Testing

/// The generated enums are closed, so every enum field on a reply the generated client decodes
/// needs a rule in `EnumRules`. The operations are the ones the generator config lets through, so
/// widening the filter without adding rules fails here.
@Suite(.timeLimit(.minutes(1)))
struct SpecCoverageTests {
    private struct Operation {
        let method: String
        let path: String
        var id: String { "\(method)\(path)" }
    }

    private struct EnumField {
        var values: Set<String> = []
        var required = false
    }

    private struct Spec {
        let root: [String: Any]

        var schemas: [String: Any] {
            ((root["components"] as? [String: Any])?["schemas"] as? [String: Any]) ?? [:]
        }

        func resolve(_ node: [String: Any]) -> [String: Any] {
            guard let reference = node["$ref"] as? String,
                let name = reference.split(separator: "/").last,
                let target = schemas[String(name)] as? [String: Any]
            else { return node }
            return resolve(target)
        }

        func members(of schema: [String: Any]) -> [[String: Any]] {
            ((schema["allOf"] as? [[String: Any]]) ?? [])
                + ((schema["oneOf"] as? [[String: Any]]) ?? [])
                + ((schema["anyOf"] as? [[String: Any]]) ?? [])
        }

        func enumValues(of node: [String: Any]) -> Set<String> {
            let schema = resolve(node)
            var values = Set((schema["enum"] as? [String]) ?? [])
            if let items = schema["items"] as? [String: Any] {
                values.formUnion(enumValues(of: items))
            }
            for member in members(of: schema) { values.formUnion(enumValues(of: member)) }
            return values
        }

        func enumFields(in node: [String: Any], seen: inout Set<String>) -> [String: EnumField] {
            var found: [String: EnumField] = [:]
            if let reference = node["$ref"] as? String {
                guard seen.insert(reference).inserted else { return found }
            }
            let schema = resolve(node)
            let children =
                members(of: schema)
                + [schema["items"], schema["additionalProperties"]].compactMap {
                    $0 as? [String: Any]
                }
            for child in children {
                merge(&found, enumFields(in: child, seen: &seen))
            }
            let required = Set((schema["required"] as? [String]) ?? [])
            let properties = (schema["properties"] as? [String: Any]) ?? [:]
            for (name, value) in properties {
                guard let property = value as? [String: Any] else { continue }
                let values = enumValues(of: property)
                if !values.isEmpty {
                    merge(
                        &found,
                        [name: EnumField(values: values, required: required.contains(name))])
                }
                merge(&found, enumFields(in: property, seen: &seen))
            }
            return found
        }

        private func merge(_ into: inout [String: EnumField], _ other: [String: EnumField]) {
            for (name, field) in other {
                var merged = into[name] ?? EnumField()
                merged.values.formUnion(field.values)
                merged.required = merged.required || field.required
                into[name] = merged
            }
        }

        func successSchemas(_ operation: Operation) -> [[String: Any]] {
            let item = (root["paths"] as? [String: Any])?[operation.path] as? [String: Any]
            let responses =
                (item?[operation.method] as? [String: Any])?["responses"] as? [String: Any] ?? [:]
            return responses.filter { $0.key.hasPrefix("2") }.flatMap { response in
                let content = (response.value as? [String: Any])?["content"] as? [String: Any]
                return (content ?? [:]).values.compactMap {
                    ($0 as? [String: Any])?["schema"] as? [String: Any]
                }
            }
        }

        func operations(at path: String) -> [Operation] {
            let item = (root["paths"] as? [String: Any])?[path] as? [String: Any] ?? [:]
            return ["get", "put", "post", "delete", "patch"].filter { item[$0] != nil }.map {
                Operation(method: $0, path: path)
            }
        }
    }

    private static let kit = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()

    private func loadSpec() throws -> Spec {
        let data = try Data(
            contentsOf: Self.kit.appendingPathComponent("Sources/AltuneAPI/openapi.json"))
        let root = try #require(try JSONSerialization.jsonObject(with: data) as? [String: Any])
        return Spec(root: root)
    }

    private func filteredPaths() throws -> [String] {
        let config = try String(
            contentsOf: Self.kit.appendingPathComponent(
                "Sources/AltuneAPI/openapi-generator-config.yaml"),
            encoding: .utf8)
        let lines = config.split(separator: "\n", omittingEmptySubsequences: false)
        let paths =
            lines
            .drop { $0 != "  paths:" }.dropFirst()
            .prefix { $0.hasPrefix("    - ") }
            .map { String($0.dropFirst(6)) }
        try #require(!paths.isEmpty, "the generator config lists no paths")
        return paths
    }

    private func generatedOperations() throws -> [Operation] {
        let spec = try loadSpec()
        return try filteredPaths().flatMap { spec.operations(at: $0) }
    }

    @Test("every enum field on a reply the client decodes has a rule with the spec's values")
    func everyEnumFieldHasARule() throws {
        let spec = try loadSpec()
        var problems: [String] = []

        for operation in try generatedOperations() {
            let rules = EnumRules.byOperation[operation.id] ?? []
            var seen: Set<String> = []
            var fields: [String: EnumField] = [:]
            for schema in spec.successSchemas(operation) {
                for (name, field) in spec.enumFields(in: schema, seen: &seen) {
                    fields[name, default: EnumField()].values.formUnion(field.values)
                    fields[name, default: EnumField()].required =
                        fields[name]?.required == true || field.required
                }
            }
            for (name, field) in fields.sorted(by: { $0.key < $1.key }) {
                guard let rule = rules.first(where: { $0.key == name }) else {
                    problems.append("\(operation.id): \(name) has no rule")
                    continue
                }
                if rule.known != field.values {
                    let knows = rule.known.sorted()
                    let has = field.values.sorted()
                    problems.append("\(operation.id): \(name) rule knows \(knows), spec has \(has)")
                }
                if rule.fallback == .drop, field.required {
                    problems.append("\(operation.id): \(name) is required, so it is not dropped")
                }
            }
        }

        #expect(problems.isEmpty, "\(problems.joined(separator: "\n"))")
    }

    @Test("a fallback value is one the generated enum accepts")
    func fallbacksAreKnown() {
        for (operation, rules) in EnumRules.byOperation {
            for rule in rules {
                if case .use(let value) = rule.fallback {
                    #expect(rule.known.contains(value), "\(operation): \(rule.key) -> \(value)")
                }
            }
        }
    }

    @Test("the rules are only for operations the generator produces")
    func noStrayRules() throws {
        let generated = Set(try generatedOperations().map(\.id))

        #expect(Set(EnumRules.byOperation.keys).isSubset(of: generated))
    }

    @Test("every filtered path is still in the spec")
    func pathsExist() throws {
        let spec = try loadSpec()

        for path in try filteredPaths() {
            #expect(!spec.operations(at: path).isEmpty, "\(path)")
        }
    }
}
