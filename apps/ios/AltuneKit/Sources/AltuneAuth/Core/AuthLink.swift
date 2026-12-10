import Foundation

/// The `type` the server's `verify` endpoint accepts.
public enum LinkType: String, Equatable, Sendable {
    case signup
    case email
    case recovery
}

/// What a link is for, and so which path of the app's scheme it arrives on.
public enum LinkKind: Equatable, Sendable, CaseIterable {
    case oauth
    case confirm
    case recovery

    fileprivate var path: String {
        switch self {
        case .oauth: return "auth/callback"
        case .confirm: return "auth/confirm"
        case .recovery: return "auth/recovery"
        }
    }

    fileprivate var allowedTypes: [LinkType] {
        switch self {
        case .oauth: return []
        case .confirm: return [.signup, .email]
        case .recovery: return [.recovery]
        }
    }
}

public enum LinkRefusal: Equatable, Sendable {
    case noSpendableCredential
    case typeNotAllowedForPath
}

/// What a link carries. `refused` is a link the server sent back with an error in it.
public enum LinkIntent: Equatable, Sendable {
    case code(flow: LinkKind, code: String)
    case hash(type: LinkType, tokenHash: String)
    case invalid(LinkRefusal)
    case refused(errorCode: String?)

    /// One credential is spent once: two deliveries of the same link share this key.
    public var credentialKey: String? {
        switch self {
        case .code(_, let code): return "code:\(code)"
        case .hash(_, let tokenHash): return "token_hash:\(tokenHash)"
        case .invalid, .refused: return nil
        }
    }
}

/// The app's own URL scheme, which the redirects of sign-up, recovery and Google sign-in name.
public struct AuthLinkHost: Equatable, Sendable {
    public static let altune = AuthLinkHost(scheme: "altune")

    private let prefix: String

    public init(scheme: String) {
        prefix = "\(scheme.lowercased())://"
    }

    public func redirectURL(for kind: LinkKind) -> String {
        prefix + kind.path
    }

    /// The intent of an incoming URL, or nil when it is not one of this app's auth links.
    public func intent(of url: String) -> LinkIntent? {
        guard url.utf8.count <= Self.maxLength, url.lowercased().hasPrefix(prefix) else {
            return nil
        }
        let parts = Self.split(String(url.dropFirst(prefix.count)))
        let path = Self.trimSlashes(parts.path)
        guard let kind = LinkKind.allCases.first(where: { $0.path == path }),
            let params = Self.params(query: parts.query, fragment: parts.fragment)
        else { return nil }
        return Self.intent(for: kind, params: params)
    }

    private static let maxLength = 4096
    private static let maxPairs = 64

    private struct Parts {
        let path: String
        let query: String
        let fragment: String
    }

    private static func split(_ rest: String) -> Parts {
        let (beforeFragment, fragment) = cut(rest, at: "#")
        let (path, query) = cut(beforeFragment, at: "?")
        return Parts(path: path, query: query, fragment: fragment)
    }

    private static func cut(_ text: String, at mark: Character) -> (String, String) {
        guard let index = text.firstIndex(of: mark) else { return (text, "") }
        return (String(text[..<index]), String(text[text.index(after: index)...]))
    }

    private static func trimSlashes(_ path: String) -> String {
        path.trimmingCharacters(in: CharacterSet(charactersIn: "/"))
    }

    /// Query and fragment pairs in one map; a fragment pair wins over a query pair of its name.
    private static func params(query: String, fragment: String) -> [String: String]? {
        let pairs = (query + "&" + fragment).split(separator: "&", omittingEmptySubsequences: true)
        guard pairs.count <= maxPairs else { return nil }
        var params: [String: String] = [:]
        for pair in query.split(separator: "&") + fragment.split(separator: "&") {
            let (rawName, rawValue) = cut(String(pair), at: "=")
            guard let name = rawName.removingPercentEncoding,
                let value = rawValue.removingPercentEncoding
            else { return nil }
            params[name] = value
        }
        return params
    }

    private static func intent(for kind: LinkKind, params: [String: String]) -> LinkIntent {
        func present(_ name: String) -> String? {
            params[name].flatMap { $0.isEmpty ? nil : $0 }
        }
        let errorCode = present("error_code") ?? present("error")
        if errorCode != nil || present("error_description") != nil {
            return .refused(errorCode: errorCode)
        }
        if let code = present("code") { return .code(flow: kind, code: code) }
        guard kind != .oauth, let tokenHash = present("token_hash") else {
            return .invalid(.noSpendableCredential)
        }
        guard let type = kind.allowedTypes.first(where: { $0.rawValue == params["type"] }) else {
            return .invalid(.typeNotAllowedForPath)
        }
        return .hash(type: type, tokenHash: tokenHash)
    }
}
