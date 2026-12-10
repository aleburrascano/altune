import AltuneOffline
import Foundation

public struct FileStoreContractViolation: Error, CustomStringConvertible {
    public let description: String
}

/// What every `FileStore` must do. The in-memory fake and the disk adapter both run it, so a
/// test against the fake means what it says about the disk.
public enum FileStoreContract {
    private static let dir = "audio"
    private static let invalidNames = [
        "", ".", "..", "a/b", "../x", "/abs", "a\\b", "tab\tname", "nul\u{0}name",
        String(repeating: "x", count: 256),
    ]

    public static func verify(makeStore: () throws -> any FileStore) throws {
        try emptyStore(makeStore())
        try roundTrip(makeStore())
        try readLimit(makeStore())
        try plainNamesOnly(makeStore())
        try adopting(makeStore())
        try renaming(makeStore())
        try deleting(makeStore())
        try directoriesAreSeparate(makeStore())
        try freeSpace(makeStore())
    }

    private static func emptyStore(_ store: any FileStore) throws {
        try require(try store.list(dir) == [], "a directory that does not exist lists no files")
        try require(
            try store.read(dir, "a", maxBytes: 10) == nil, "a file that is not there reads as nil")
        try require(store.location(dir, "a") == nil, "a file that is not there has no location")
        try require(
            (try? store.delete(dir, "a")) != nil, "deleting a file that is not there is no error")
    }

    private static func roundTrip(_ store: any FileStore) throws {
        try store.write(Data("one".utf8), dir, "b.mp3")
        try store.write(Data("three".utf8), dir, "a.mp3")
        try require(
            try store.read(dir, "b.mp3", maxBytes: 10) == Data("one".utf8),
            "a written file reads back unchanged")
        try require(
            try store.list(dir) == [
                StoredFile(name: "a.mp3", size: 5), StoredFile(name: "b.mp3", size: 3),
            ], "the list names each file with its size, by name")
        try store.write(Data("replaced".utf8), dir, "b.mp3")
        try require(
            try store.read(dir, "b.mp3", maxBytes: 10) == Data("replaced".utf8),
            "writing again replaces the file")
        try require(store.location(dir, "b.mp3") != nil, "an existing file has a location")
    }

    private static func readLimit(_ store: any FileStore) throws {
        try store.write(Data(count: 10), dir, "big")
        try require(try store.read(dir, "big", maxBytes: 10)?.count == 10, "at the limit reads")
        try expect(.tooLarge, "a file past the limit is refused") {
            _ = try store.read(dir, "big", maxBytes: 9)
        }
    }

    private static func plainNamesOnly(_ store: any FileStore) throws {
        for name in invalidNames {
            try expect(.invalidName, "write refuses the name \(name.debugDescription)") {
                try store.write(Data(), dir, name)
            }
            try expect(.invalidName, "read refuses the name \(name.debugDescription)") {
                _ = try store.read(dir, name, maxBytes: 1)
            }
            try expect(.invalidName, "delete refuses the name \(name.debugDescription)") {
                try store.delete(dir, name)
            }
            try require(
                store.location(dir, name) == nil, "no location for \(name.debugDescription)")
            try expect(.invalidName, "the directory \(name.debugDescription) is refused") {
                _ = try store.list(name)
            }
        }
    }

    private static func adopting(_ store: any FileStore) throws {
        let source = FileManager.default.temporaryDirectory
            .appendingPathComponent("adopt-\(UUID().uuidString)")
        try Data("fetched".utf8).write(to: source)
        defer { try? FileManager.default.removeItem(at: source) }
        try store.write(Data("old".utf8), dir, "adopted")
        try store.adopt(source, dir, "adopted")
        try require(
            try store.read(dir, "adopted", maxBytes: 100) == Data("fetched".utf8),
            "an adopted file replaces the old one")
        try require(
            !FileManager.default.fileExists(atPath: source.path), "the adopted source is gone")
    }

    private static func renaming(_ store: any FileStore) throws {
        try store.write(Data("part".utf8), dir, "x.tmp")
        try store.write(Data("old".utf8), dir, "x")
        try store.rename(dir, from: "x.tmp", to: "x")
        try require(
            try store.read(dir, "x", maxBytes: 100) == Data("part".utf8),
            "rename replaces the target")
        try require(try store.read(dir, "x.tmp", maxBytes: 100) == nil, "rename moves the source")
        try expect(.missing, "renaming a file that is not there says so") {
            try store.rename(dir, from: "nothing", to: "y")
        }
    }

    private static func deleting(_ store: any FileStore) throws {
        try store.write(Data("x".utf8), dir, "gone")
        try store.delete(dir, "gone")
        try require(try store.read(dir, "gone", maxBytes: 10) == nil, "a deleted file is gone")
        try require(store.location(dir, "gone") == nil, "a deleted file has no location")
    }

    private static func directoriesAreSeparate(_ store: any FileStore) throws {
        try store.write(Data("1".utf8), "first", "same")
        try store.write(Data("22".utf8), "second", "same")
        try require(
            try store.read("first", "same", maxBytes: 10) == Data("1".utf8),
            "the same name in two directories is two files")
        try store.delete("first", "same")
        try require(
            try store.read("second", "same", maxBytes: 10) == Data("22".utf8),
            "deleting in one directory leaves the other")
    }

    private static func freeSpace(_ store: any FileStore) throws {
        if let free = store.freeBytes() { try require(free >= 0, "free space is not negative") }
    }

    private static func expect(
        _ error: FileStoreError, _ what: String, _ body: () throws -> Void
    ) throws {
        do {
            try body()
        } catch let thrown as FileStoreError {
            try require(thrown == error, "\(what): got \(thrown)")
            return
        }
        throw FileStoreContractViolation(description: "\(what): nothing was thrown")
    }

    private static func require(_ condition: Bool, _ what: String) throws {
        guard condition else { throw FileStoreContractViolation(description: what) }
    }
}
