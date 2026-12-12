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

    public static func isReported(source: ClientErrorSource, kind: ErrorKind) -> Bool {
        kind == .failure || !filteredSources.contains(source)
    }

    public static func event(
        source: ClientErrorSource,
        facts: ErrorFacts,
        appVersion: String,
        suppressed: Int
    ) -> ClientEvent {
        let event = ClientEvent.buildClientError(
            source: EventClientErrorSource(rawValue: source.rawValue),
            message: trimmed(facts.message, maxMessage),
            stack: facts.stack.map { Optional(trimmed($0, maxStack)) },
            appVersion: EventAppVersionID(appVersion),
            suppressedRepeats: suppressed > 0 ? .some(suppressed) : .none)
        guard let correlation = facts.correlationID else { return event }
        return event.withPayloadValue("correlation_id", .string(correlation))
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
