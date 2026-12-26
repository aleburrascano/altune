import Foundation
import HTTPTypes
import OpenAPIRuntime

public struct EnumRule: Equatable, Sendable {
    public enum Fallback: Equatable, Sendable {
        case use(String)
        case drop
        case dropObject
    }

    public let key: String
    public let known: Set<String>
    public let fallback: Fallback
    public let parentKey: String?

    public init(
        key: String, known: some Sequence<String>, fallback: Fallback, parentKey: String? = nil
    ) {
        self.key = key
        self.known = Set(known)
        self.fallback = fallback
        self.parentKey = parentKey
    }

    func applies(under parent: String?) -> Bool {
        parentKey == nil || parentKey == parent
    }
}

public enum EnumFallback {
    private static let longestWord = 40

    public static func rule(
        for key: String, under parent: String?, in rules: [EnumRule]
    ) -> EnumRule? {
        rules.first { $0.key == key && $0.applies(under: parent) }
    }

    public static func apply(
        _ rules: [EnumRule], to body: Data, warn: (String) -> Void = { _ in }
    ) -> Data {
        guard !rules.isEmpty,
            let tree = try? JSONSerialization.jsonObject(with: body, options: [.fragmentsAllowed])
        else { return body }
        var changes: Set<String> = []
        let keyed = Dictionary(rules.map { ($0.key, $0) }, uniquingKeysWith: { first, _ in first })
        guard let fixed = fix(tree, keyed, parent: nil, &changes), !changes.isEmpty,
            let data = try? JSONSerialization.data(
                withJSONObject: fixed, options: [.fragmentsAllowed])
        else { return body }
        for change in changes.sorted() { warn(change) }
        return data
    }

    private static func fix(
        _ value: Any,
        _ rules: [String: EnumRule],
        parent: String?,
        _ changes: inout Set<String>
    ) -> Any? {
        if let object = value as? [String: Any] {
            var result: [String: Any] = [:]
            for (key, child) in object {
                guard let rule = rules[key], rule.applies(under: parent),
                    let text = child as? String, !rule.known.contains(text)
                else {
                    result[key] = fix(child, rules, parent: key, &changes)
                    continue
                }
                let unknown = "an unknown \(key), \(text.prefix(longestWord))"
                switch rule.fallback {
                case .use(let replacement):
                    changes.insert("read \(unknown), as \(replacement)")
                    result[key] = replacement
                case .drop:
                    changes.insert("left out \(unknown)")
                case .dropObject:
                    changes.insert("left out an item with \(unknown)")
                    return nil
                }
            }
            return result
        }
        if let array = value as? [Any] {
            return array.compactMap { fix($0, rules, parent: parent, &changes) }
        }
        return value
    }
}

public struct EnumFallbackMiddleware: ClientMiddleware {
    private static let largestReply = 16 << 20

    private let rulesByOperation: [String: [EnumRule]]
    private var warn: @Sendable (String) -> Void = { _ in }

    public init(rulesByOperation: [String: [EnumRule]]) {
        self.rulesByOperation = rulesByOperation
    }

    public func reporting(_ warn: @escaping @Sendable (String) -> Void) -> Self {
        var reporting = self
        reporting.warn = warn
        return reporting
    }

    public func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        let (response, responseBody) = try await next(request, body, baseURL)
        guard let rules = rulesByOperation[operationID], let responseBody,
            response.status.kind == .successful
        else { return (response, responseBody) }
        let data = try await Data(collecting: responseBody, upTo: Self.largestReply)
        return (response, HTTPBody(EnumFallback.apply(rules, to: data, warn: warn)))
    }
}
