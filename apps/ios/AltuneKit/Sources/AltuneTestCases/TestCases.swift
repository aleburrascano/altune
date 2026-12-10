import Foundation

/// Reads the shared cases under `packages/test-cases` by path, so the Swift tests run the same
/// JSON files as the web tests.
///
/// The repo root is found by walking up from the calling file, so a test passes nothing but the
/// path of the case file below `packages/test-cases`, such as `playback/insert.json`.
public enum TestCases {
    public enum Failure: Error, Equatable {
        case rootNotFound(searchedFrom: String)
        case invalidPath(String)
        case missing(String)
    }

    public static func root(from file: String = #filePath) throws -> URL {
        var directory = URL(fileURLWithPath: file).deletingLastPathComponent()
        while true {
            let candidate = directory.appendingPathComponent(
                "packages/test-cases", isDirectory: true)
            var isDirectory: ObjCBool = false
            let exists = FileManager.default.fileExists(
                atPath: candidate.path, isDirectory: &isDirectory)
            if exists && isDirectory.boolValue {
                return candidate.standardizedFileURL
            }
            let parent = directory.deletingLastPathComponent()
            guard parent.path != directory.path else {
                throw Failure.rootNotFound(searchedFrom: file)
            }
            directory = parent
        }
    }

    public static func data(_ path: String, from file: String = #filePath) throws -> Data {
        let url = try resolve(path, from: file)
        guard let data = FileManager.default.contents(atPath: url.path) else {
            throw Failure.missing(path)
        }
        return data
    }

    public static func decode<Value: Decodable>(
        _ type: Value.Type, at path: String, from file: String = #filePath
    ) throws -> Value {
        try JSONDecoder().decode(type, from: data(path, from: file))
    }

    /// The `.json` files directly inside a directory below the cases root, as sorted paths that
    /// `data` and `decode` accept.
    public static func jsonPaths(
        in directory: String,
        from file: String = #filePath
    ) throws -> [String] {
        let url = try resolve(directory, from: file)
        guard let names = try? FileManager.default.contentsOfDirectory(atPath: url.path) else {
            throw Failure.missing(directory)
        }
        return names.filter { $0.hasSuffix(".json") }.sorted().map { "\(directory)/\($0)" }
    }

    private static func resolve(_ path: String, from file: String) throws -> URL {
        let parts = path.split(separator: "/", omittingEmptySubsequences: false)
        guard !path.isEmpty, !path.hasPrefix("/"),
            !parts.contains(where: { $0.isEmpty || $0 == "." || $0 == ".." })
        else { throw Failure.invalidPath(path) }
        let root = try root(from: file)
        let url = root.appendingPathComponent(path).resolvingSymlinksInPath()
        guard url.path.hasPrefix(root.resolvingSymlinksInPath().path + "/") else {
            throw Failure.invalidPath(path)
        }
        return url
    }
}
