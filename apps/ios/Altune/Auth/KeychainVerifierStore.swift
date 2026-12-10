import AltuneAuth
import Foundation

struct KeychainVerifierStore: VerifierStore {
    static let defaultService = "com.altune.app.native.verifier"

    private let item: KeychainItem

    init(service: String = KeychainVerifierStore.defaultService) {
        item = KeychainItem(service: service, account: "verifier", noun: "sign-in verifier")
    }

    func load() async throws(SessionStoreError) -> String? {
        guard let data = try item.read() else { return nil }
        guard let verifier = String(data: data, encoding: .utf8) else { throw .unreadable }
        return verifier
    }

    func save(_ verifier: String) async throws(SessionStoreError) {
        try item.write(Data(verifier.utf8))
    }

    func clear() async throws(SessionStoreError) {
        try item.delete()
    }
}
