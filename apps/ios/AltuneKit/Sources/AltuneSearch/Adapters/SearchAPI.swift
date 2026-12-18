import AltuneAPI
import AltuneShared

struct UnexpectedReply: Error {}

struct SearchAPI: Sendable {
    let client: any APIProtocol

    func call<Value>(_ operation: () async throws -> Value) async throws(RequestFailure) -> Value {
        do {
            return try await operation()
        } catch {
            throw RequestFailure(from: error)
        }
    }
}
