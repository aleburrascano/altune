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
}

public enum EnumFallback {
    private typealias RulesByKey = [String: [EnumRule]]

    private enum Reading {
        case keep(Any)
        case leaveOut
        case dropParent
    }

    private static let longestWord = 40

    public static func rule(
        for key: String, under parent: String?, in rules: [EnumRule]
    ) -> EnumRule? {
        chosen(rules.filter { $0.key == key }, under: parent)
    }

    private static func chosen(_ candidates: [EnumRule]?, under parent: String?) -> EnumRule? {
        guard let candidates else { return nil }
        return candidates.first { $0.parentKey == parent }
            ?? candidates.first { $0.parentKey == nil }
    }

    public static func apply(
        _ rules: [EnumRule], to body: Data, warn: (String) -> Void = { _ in }
    ) -> Data {
        guard !rules.isEmpty,
            let tree = try? JSONSerialization.jsonObject(with: body, options: [.fragmentsAllowed])
        else { return body }
        var changes: Set<String> = []
        let byKey = Dictionary(grouping: rules, by: \.key)
        guard let fixed = fix(tree, byKey, parent: nil, &changes), !changes.isEmpty,
            let data = try? JSONSerialization.data(
                withJSONObject: fixed, options: [.fragmentsAllowed])
        else { return body }
        for change in changes.sorted() { warn(change) }
        return data
    }

    private static func fix(
        _ value: Any, _ rules: RulesByKey, parent: String?, _ changes: inout Set<String>
    ) -> Any? {
        if let object = value as? [String: Any] {
            var result: [String: Any] = [:]
            for (key, child) in object {
                let rule = chosen(rules[key], under: parent)
                switch read(child, key, by: rule, rules, &changes) {
                case .keep(let fixed):
                    result[key] = fixed
                case .leaveOut:
                    continue
                case .dropParent:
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

    private static func read(
        _ child: Any,
        _ key: String,
        by rule: EnumRule?,
        _ rules: RulesByKey,
        _ changes: inout Set<String>
    ) -> Reading {
        if let rule, let text = child as? String {
            return word(text, key, by: rule, &changes)
        }
        if let rule, let list = child as? [Any] {
            return words(list, key, by: rule, rules, &changes)
        }
        return nested(child, under: key, rules, &changes)
    }

    private static func nested(
        _ child: Any, under key: String, _ rules: RulesByKey, _ changes: inout Set<String>
    ) -> Reading {
        guard let fixed = fix(child, rules, parent: key, &changes) else { return .leaveOut }
        return .keep(fixed)
    }

    private static func words(
        _ list: [Any],
        _ key: String,
        by rule: EnumRule,
        _ rules: RulesByKey,
        _ changes: inout Set<String>
    ) -> Reading {
        var kept: [Any] = []
        for item in list {
            let reading: Reading
            if let text = item as? String {
                reading = word(text, key, by: rule, &changes)
            } else {
                reading = nested(item, under: key, rules, &changes)
            }
            switch reading {
            case .keep(let fixed):
                kept.append(fixed)
            case .leaveOut:
                continue
            case .dropParent:
                return .dropParent
            }
        }
        return .keep(kept)
    }

    private static func word(
        _ text: String, _ key: String, by rule: EnumRule, _ changes: inout Set<String>
    ) -> Reading {
        guard !rule.known.contains(text) else { return .keep(text) }
        let unknown = "an unknown \(key), \(text.prefix(longestWord))"
        switch rule.fallback {
        case .use(let replacement):
            changes.insert("read \(unknown), as \(replacement)")
            return .keep(replacement)
        case .drop:
            changes.insert("left out \(unknown)")
            return .leaveOut
        case .dropObject:
            changes.insert("left out an item with \(unknown)")
            return .dropParent
        }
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
