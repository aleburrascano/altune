import Foundation

struct PinnedFiles: Sendable {
    static let directory = "offline-audio"

    let store: any FileStore

    func list() -> [StoredFile]? {
        try? store.list(Self.directory)
    }

    func totalBytes() -> Int64 {
        (list() ?? []).reduce(0) { $0 + $1.size }
    }

    func isFull(_ limits: OfflineLimits) -> Bool {
        StorageRules.isFull(
            pinnedBytes: totalBytes(), freeBytes: store.freeBytes(), limits: limits)
    }

    @discardableResult
    func delete(_ name: String) -> Bool {
        (try? store.delete(Self.directory, name)) != nil
    }

    func deleteAll() -> Bool {
        guard let files = list() else { return false }
        let results = files.map { delete($0.name) }
        return results.allSatisfy { $0 }
    }

    func finish(_ partial: String, as name: String) throws(FileStoreError) {
        try store.rename(Self.directory, from: partial, to: name)
    }

    func location(_ name: String) -> URL? {
        store.location(Self.directory, name)
    }

    func size(of name: String) -> Int64? {
        list()?.first { $0.name == name }?.size
    }
}
