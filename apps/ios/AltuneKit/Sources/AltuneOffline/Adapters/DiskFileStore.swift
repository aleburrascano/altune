import Foundation

/// The file store on the device's disk, under one root folder. Made for Application Support
/// (`applicationSupport()`): the system never clears it to free space, as it may the caches, and
/// the root is excluded from the iCloud and iTunes backup, since the audio can be downloaded
/// again.
public struct DiskFileStore: FileStore {
    private let root: URL

    /// Makes the root folder if it is not there and marks it as not to be backed up.
    public init(root: URL) throws(FileStoreError) {
        self.root = root.standardizedFileURL
        try Self.makeRootExcludedFromBackup(self.root)
    }

    /// The store under `<Application Support>/<folder>`.
    public static func applicationSupport(
        folder: String = "offline-store"
    ) throws(FileStoreError) -> DiskFileStore {
        guard FileNames.isPlain(folder) else { throw FileStoreError.invalidName }
        let base: URL
        do {
            base = try FileManager.default.url(
                for: .applicationSupportDirectory, in: .userDomainMask, appropriateFor: nil,
                create: true)
        } catch {
            throw FileStoreError.ioFailure
        }
        return try DiskFileStore(root: base.appendingPathComponent(folder, isDirectory: true))
    }

    public func list(_ directory: String) throws(FileStoreError) -> [StoredFile] {
        let folder = try folderURL(directory)
        guard FileManager.default.fileExists(atPath: folder.path) else { return [] }
        let keys: [URLResourceKey] = [.fileSizeKey, .isRegularFileKey]
        let urls: [URL]
        do {
            urls = try FileManager.default.contentsOfDirectory(
                at: folder, includingPropertiesForKeys: keys)
        } catch {
            throw Self.failure(of: error)
        }
        return urls.compactMap { url -> StoredFile? in
            guard let values = try? url.resourceValues(forKeys: Set(keys)),
                values.isRegularFile == true
            else { return nil }
            return StoredFile(name: url.lastPathComponent, size: Int64(values.fileSize ?? 0))
        }.sorted { $0.name < $1.name }
    }

    public func read(
        _ directory: String, _ name: String, maxBytes: Int
    ) throws(FileStoreError) -> Data? {
        let file = try fileURL(directory, name)
        guard FileManager.default.fileExists(atPath: file.path) else { return nil }
        do {
            let size = try file.resourceValues(forKeys: [.fileSizeKey]).fileSize ?? 0
            guard size <= maxBytes else { throw FileStoreError.tooLarge }
            return try Data(contentsOf: file)
        } catch let error as FileStoreError {
            throw error
        } catch {
            throw Self.failure(of: error)
        }
    }

    public func write(
        _ data: Data, _ directory: String, _ name: String
    ) throws(FileStoreError) {
        let file = try fileURL(directory, name)
        do {
            try FileManager.default.createDirectory(
                at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
            try data.write(to: file, options: .atomic)
        } catch {
            throw Self.failure(of: error)
        }
    }

    public func adopt(
        _ source: URL, _ directory: String, _ name: String
    ) throws(FileStoreError) {
        let file = try fileURL(directory, name)
        do {
            try FileManager.default.createDirectory(
                at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
            if FileManager.default.fileExists(atPath: file.path) {
                try FileManager.default.removeItem(at: file)
            }
            try FileManager.default.moveItem(at: source, to: file)
        } catch {
            throw Self.failure(of: error)
        }
    }

    public func rename(
        _ directory: String, from old: String, to new: String
    ) throws(FileStoreError) {
        let source = try fileURL(directory, old)
        let target = try fileURL(directory, new)
        guard FileManager.default.fileExists(atPath: source.path) else {
            throw FileStoreError.missing
        }
        do {
            if FileManager.default.fileExists(atPath: target.path) {
                _ = try FileManager.default.replaceItemAt(target, withItemAt: source)
            } else {
                try FileManager.default.moveItem(at: source, to: target)
            }
        } catch {
            throw Self.failure(of: error)
        }
    }

    public func delete(_ directory: String, _ name: String) throws(FileStoreError) {
        let file = try fileURL(directory, name)
        guard FileManager.default.fileExists(atPath: file.path) else { return }
        do {
            try FileManager.default.removeItem(at: file)
        } catch {
            throw Self.failure(of: error)
        }
    }

    public func location(_ directory: String, _ name: String) -> URL? {
        guard let file = try? fileURL(directory, name),
            FileManager.default.fileExists(atPath: file.path)
        else { return nil }
        return file
    }

    public func freeBytes() -> Int64? {
        let attributes = try? FileManager.default.attributesOfFileSystem(forPath: root.path)
        return (attributes?[.systemFreeSize] as? NSNumber)?.int64Value
    }

    private func folderURL(_ directory: String) throws(FileStoreError) -> URL {
        guard FileNames.isPlain(directory) else { throw FileStoreError.invalidName }
        return root.appendingPathComponent(directory, isDirectory: true)
    }

    private func fileURL(_ directory: String, _ name: String) throws(FileStoreError) -> URL {
        guard FileNames.isPlain(name) else { throw FileStoreError.invalidName }
        return try folderURL(directory).appendingPathComponent(name, isDirectory: false)
    }

    private static func makeRootExcludedFromBackup(_ root: URL) throws(FileStoreError) {
        do {
            try FileManager.default.createDirectory(
                at: root, withIntermediateDirectories: true)
            var values = URLResourceValues()
            values.isExcludedFromBackup = true
            var folder = root
            try folder.setResourceValues(values)
        } catch {
            throw failure(of: error)
        }
    }

    private static func failure(of error: any Error) -> FileStoreError {
        let code = (error as NSError).code
        let outOfSpace = code == NSFileWriteOutOfSpaceError || code == Int(ENOSPC)
        return outOfSpace ? .noSpace : .ioFailure
    }
}
