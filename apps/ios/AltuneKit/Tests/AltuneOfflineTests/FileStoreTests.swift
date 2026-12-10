import AltuneOffline
import AltuneOfflineTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct FileStoreTests {
    @Test("the in-memory store keeps the contract")
    func inMemory() throws {
        try FileStoreContract.verify { InMemoryFileStore() }
    }

    @Test("the disk store keeps the contract")
    func disk() throws {
        let parent = try TempFolder()
        defer { parent.remove() }
        try FileStoreContract.verify { try DiskFileStore(root: parent.fresh()) }
    }

    @Test("the disk store makes its root and marks it not to be backed up")
    func excludedFromBackup() throws {
        let parent = try TempFolder()
        defer { parent.remove() }
        let root = parent.fresh()
        _ = try DiskFileStore(root: root)
        var isDirectory: ObjCBool = false
        #expect(FileManager.default.fileExists(atPath: root.path, isDirectory: &isDirectory))
        #expect(isDirectory.boolValue)
        #if canImport(Darwin)
            let values = try root.resourceValues(forKeys: [.isExcludedFromBackupKey])
            #expect(values.isExcludedFromBackup == true)
        #endif
    }

    @Test("the disk store keeps every file inside its root")
    func staysInRoot() throws {
        let parent = try TempFolder()
        defer { parent.remove() }
        let root = parent.fresh()
        let store = try DiskFileStore(root: root)
        try store.write(Data("x".utf8), "audio", "a.mp3")
        #expect(
            store.location("audio", "a.mp3")?.path.hasPrefix(root.standardizedFileURL.path + "/")
                == true)
        #expect(throws: FileStoreError.invalidName) {
            try store.write(Data("x".utf8), "audio", "../escape.mp3")
        }
        #expect(throws: FileStoreError.invalidName) {
            try store.write(Data("x".utf8), "..", "escape.mp3")
        }
        #expect(
            !FileManager.default.fileExists(
                atPath: parent.url.appendingPathComponent("escape.mp3").path))
    }

    @Test("the disk store says how much space is free")
    func freeSpace() throws {
        let parent = try TempFolder()
        defer { parent.remove() }
        let store = try DiskFileStore(root: parent.fresh())
        let free = try #require(store.freeBytes())
        #expect(free > 0)
    }

    @Test("the Application Support store refuses a folder name that is not plain")
    func applicationSupportName() {
        #expect(throws: FileStoreError.invalidName) {
            _ = try DiskFileStore.applicationSupport(folder: "../elsewhere")
        }
    }
}

/// A folder under the system temporary folder that a test makes and removes.
struct TempFolder {
    let url: URL

    init() throws {
        url = FileManager.default.temporaryDirectory
            .appendingPathComponent("offline-tests-\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: url, withIntermediateDirectories: true)
    }

    /// A folder path nothing has made yet.
    func fresh() -> URL {
        url.appendingPathComponent(UUID().uuidString, isDirectory: true)
    }

    func remove() {
        try? FileManager.default.removeItem(at: url)
    }
}
