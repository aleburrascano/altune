import AltuneShared

extension Result where Failure == RequestFailure {
    init(
        isolation: isolated (any Actor)? = #isolation,
        asking ask: () async throws(RequestFailure) -> Success
    ) async {
        do throws(RequestFailure) {
            self = .success(try await ask())
        } catch {
            self = .failure(error)
        }
    }

    var failure: RequestFailure? {
        guard case .failure(let error) = self else { return nil }
        return error
    }
}
