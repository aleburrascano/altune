import Foundation

/// The pinned audio files, and the one folder they live in. Every call that reads the folder
/// treats a failure to read it as "could not tell", never as "empty".
struct PinnedFiles: Sendable {
    static let directory = "offline-audio"

    let store: any FileStore

    /// Nil when the folder could not be read.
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

    /// True when the file is gone afterwards.
    @discardableResult
    func delete(_ name: String) -> Bool {
        (try? store.delete(Self.directory, name)) != nil
    }

    /// Removes every file, finished or not. True only when none is left.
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
