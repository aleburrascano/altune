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
    public static func apply(_ rules: [EnumRule], to body: Data) -> Data {
        guard !rules.isEmpty,
            let tree = try? JSONSerialization.jsonObject(with: body, options: [.fragmentsAllowed])
        else { return body }
        var changed = false
        let keyed = Dictionary(rules.map { ($0.key, $0) }, uniquingKeysWith: { first, _ in first })
        guard let fixed = fix(tree, keyed, parent: nil, &changed), changed,
            let data = try? JSONSerialization.data(
                withJSONObject: fixed, options: [.fragmentsAllowed])
        else { return body }
        return data
    }

    private static func fix(
        _ value: Any,
        _ rules: [String: EnumRule],
        parent: String?,
        _ changed: inout Bool
    ) -> Any? {
        if let object = value as? [String: Any] {
            var result: [String: Any] = [:]
            for (key, child) in object {
                guard let rule = rules[key], rule.applies(under: parent),
                    let text = child as? String, !rule.known.contains(text)
                else {
                    result[key] = fix(child, rules, parent: key, &changed)
                    continue
                }
                changed = true
                switch rule.fallback {
                case .use(let replacement): result[key] = replacement
                case .drop: break
                case .dropObject: return nil
                }
            }
            return result
        }
        if let array = value as? [Any] {
            return array.compactMap { fix($0, rules, parent: parent, &changed) }
        }
        return value
    }
}

public struct EnumFallbackMiddleware: ClientMiddleware {
    private static let largestReply = 16 << 20

    private let rulesByOperation: [String: [EnumRule]]

    public init(rulesByOperation: [String: [EnumRule]]) {
        self.rulesByOperation = rulesByOperation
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
        return (response, HTTPBody(EnumFallback.apply(rules, to: data)))
    }
}
