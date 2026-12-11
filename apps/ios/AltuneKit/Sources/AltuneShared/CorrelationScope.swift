import Foundation

public enum CorrelationScope {
    public static let headerName = "X-Correlation-ID"

    @TaskLocal public static var current: String?

    public static func run<Result>(
        _ id: String,
        operation: nonisolated(nonsending) () async throws -> Result
    ) async rethrows -> Result {
        try await $current.withValue(id, operation: operation)
    }

    public static func idForRequest() -> String {
        current ?? UUID().uuidString.lowercased()
    }
}
