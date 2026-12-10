import AltuneShared
import Foundation

public enum ClientErrorSource: String, CaseIterable, Sendable {
    case uncaught
    case unhandledRejection = "unhandled_rejection"
    case boundary
    case query
    case mutation
    case playback
}

public enum ErrorKind: Equatable, Sendable {
    case failure
    case cancelled
    case sessionEnded
}

public struct ErrorFacts: Equatable, Sendable {
    public let message: String
    public let stack: String?
    public let correlationID: String?

    public init(message: String, stack: String? = nil, correlationID: String? = nil) {
        self.message = message
        self.stack = stack
        self.correlationID = correlationID
    }

    public init(_ error: any Error) {
        let described = (error as? any LocalizedError)?.errorDescription
        self.init(message: described ?? String(describing: error))
    }
}

/// Held to `packages/test-cases/telemetry/client-errors.json`.
public enum ClientErrors {
    public static let maxMessage = 500
    public static let maxStack = 4_000
    public static let dedupeWindowMs = 60_000
    public static let dedupeStackHead = 200
    public static let maxTracked = 50

    private static let filteredSources: Set<ClientErrorSource> = [.query, .mutation]

    public static func kind(of error: any Error) -> ErrorKind {
        if error is CancellationError { return .cancelled }
        if let url = error as? URLError, url.code == .cancelled { return .cancelled }
        guard let failure = error as? RequestFailure else { return .failure }
        switch failure {
        case .cancelled:
            return .cancelled
        case .refused(.unauthorized):
            return .sessionEnded
        default:
            return .failure
        }
    }

    /// A cancelled or session-ended query or mutation is not an error; anything thrown out of a
    /// screen or to the global handler is, whatever it was.
    public static func isReported(source: ClientErrorSource, kind: ErrorKind) -> Bool {
        kind == .failure || !filteredSources.contains(source)
    }

    public static func payload(
        source: ClientErrorSource,
        facts: ErrorFacts,
        appVersion: String
    ) -> Payload {
        var payload: Payload = [
            "source": .string(source.rawValue),
            "message": .string(trimmed(facts.message, maxMessage)),
            "app_version": .string(appVersion),
        ]
        if let stack = facts.stack { payload["stack"] = .string(trimmed(stack, maxStack)) }
        if let correlation = facts.correlationID {
            payload["correlation_id"] = .string(correlation)
        }
        return payload
    }

    public static func dedupeKey(source: ClientErrorSource, facts: ErrorFacts) -> String {
        [
            source.rawValue,
            trimmed(facts.message, maxMessage),
            prefix(facts.stack ?? "", dedupeStackHead),
        ].joined(separator: "\n")
    }

    public static func isInsideWindow(startMs: Int, nowMs: Int) -> Bool {
        let elapsed = nowMs - startMs
        return elapsed >= 0 && elapsed < dedupeWindowMs
    }

    /// Cut to `max` UTF-16 units (what the web counts) without splitting a character, and marked.
    static func trimmed(_ text: String, _ max: Int) -> String {
        text.utf16.count > max ? prefix(text, max) + "…" : text
    }

    private static func prefix(_ text: String, _ max: Int) -> String {
        var units = 0
        var kept = String.UnicodeScalarView()
        for scalar in text.unicodeScalars {
            units += scalar.value > 0xFFFF ? 2 : 1
            if units > max { break }
            kept.append(scalar)
        }
        return String(kept)
    }
}
