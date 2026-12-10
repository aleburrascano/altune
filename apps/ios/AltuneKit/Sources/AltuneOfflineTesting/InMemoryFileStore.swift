import AltuneOffline
import Foundation

/// A `FileStore` that keeps its files in memory. It passes `FileStoreContract`, and a test can
/// make it fail to delete a file or report how much space is free.
public final class InMemoryFileStore: FileStore, @unchecked Sendable {
    private let lock = NSLock()
    private var folders: [String: [String: Data]] = [:]
    private var undeletable: Set<String> = []
    private var unwritable: Set<String> = []
    private var free: Int64? = 100_000_000_000

    public init() {}

    /// Deleting a file with one of these names fails with `io` until it is cleared.
    public func failDeleting(_ names: Set<String>) {
        lock.withLock { undeletable = names }
    }

    /// Writing into one of these directories fails with `io` until it is cleared.
    public func failWriting(in directories: Set<String>) {
        lock.withLock { unwritable = directories }
    }

    public func setFreeBytes(_ bytes: Int64?) {
        lock.withLock { free = bytes }
    }

    public func names(in directory: String) -> [String] {
        lock.withLock { (folders[directory] ?? [:]).keys.sorted() }
    }

    public func list(_ directory: String) throws(FileStoreError) -> [StoredFile] {
        guard FileNames.isPlain(directory) else { throw FileStoreError.invalidName }
        return lock.withLock {
            (folders[directory] ?? [:]).map {
                StoredFile(name: $0.key, size: Int64($0.value.count))
            }
            .sorted { $0.name < $1.name }
        }
    }

    public func read(
        _ directory: String, _ name: String, maxBytes: Int
    ) throws(FileStoreError) -> Data? {
        try check(directory, name)
        let data = lock.withLock { folders[directory]?[name] }
        guard let data else { return nil }
        guard data.count <= maxBytes else { throw FileStoreError.tooLarge }
        return data
    }

    public func write(
        _ data: Data, _ directory: String, _ name: String
    ) throws(FileStoreError) {
        try check(directory, name)
        let refused = lock.withLock { unwritable.contains(directory) }
        if refused { throw FileStoreError.ioFailure }
        lock.withLock { folders[directory, default: [:]][name] = data }
    }

    public func adopt(
        _ source: URL, _ directory: String, _ name: String
    ) throws(FileStoreError) {
        try check(directory, name)
        guard let data = try? Data(contentsOf: source) else { throw FileStoreError.ioFailure }
        try? FileManager.default.removeItem(at: source)
        lock.withLock { folders[directory, default: [:]][name] = data }
    }

    public func rename(
        _ directory: String, from old: String, to new: String
    ) throws(FileStoreError) {
        try check(directory, old)
        try check(directory, new)
        let moved: Bool = lock.withLock {
            guard let data = folders[directory]?[old] else { return false }
            folders[directory]?[old] = nil
            folders[directory]?[new] = data
            return true
        }
        if !moved { throw FileStoreError.missing }
    }

    public func delete(_ directory: String, _ name: String) throws(FileStoreError) {
        try check(directory, name)
        let refused: Bool = lock.withLock {
            guard folders[directory]?[name] != nil else { return false }
            if undeletable.contains(name) { return true }
            folders[directory]?[name] = nil
            return false
        }
        if refused { throw FileStoreError.ioFailure }
    }

    public func location(_ directory: String, _ name: String) -> URL? {
        guard FileNames.isPlain(directory), FileNames.isPlain(name) else { return nil }
        let exists = lock.withLock { folders[directory]?[name] != nil }
        guard exists else { return nil }
        return URL(string: "memory://store")?.appendingPathComponent(directory)
            .appendingPathComponent(name)
    }

    public func freeBytes() -> Int64? {
        lock.withLock { free }
    }

    private func check(_ directory: String, _ name: String) throws(FileStoreError) {
        guard FileNames.isPlain(directory), FileNames.isPlain(name) else {
            throw FileStoreError.invalidName
        }
    }
}
