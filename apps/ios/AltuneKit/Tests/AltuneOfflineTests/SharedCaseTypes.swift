import AltuneOffline
import AltuneShared
import Foundation

/// The JSON shapes of `Cases/*.json`, and the loader for them.

enum OfflineCases {
    struct Missing: Error {
        let name: String
    }

    private static var folder: URL {
        Bundle.module.resourceURL?.appendingPathComponent("Cases", isDirectory: true)
            ?? Bundle.module.bundleURL
    }

    static func fileNames() throws -> [String] {
        let names = try FileManager.default.contentsOfDirectory(atPath: folder.path)
        return names.filter { $0.hasSuffix(".json") }.sorted()
    }

    static func decode<Value: Decodable>(_ type: Value.Type, at name: String) throws -> Value {
        guard
            let data = FileManager.default.contents(
                atPath: folder.appendingPathComponent(name).path)
        else { throw Missing(name: name) }
        return try JSONDecoder().decode(type, from: data)
    }
}

struct LimitsFile: Decodable {
    struct Standard: Decodable {
        let maxPinnedBytes: Int64
        let minFreeBytes: Int64
        let maxAttempts: Int
        let retryBaseMs: Int
        let downloadTimeoutSeconds: Double
        let maxConcurrentDownloads: Int
    }

    struct StorageCase: Decodable {
        let name: String
        let pinnedBytes: Int64
        let freeBytes: Int64?
        let full: Bool
    }

    let standard: Standard
    let storageFull: [StorageCase]
}

struct RetryFile: Decodable {
    struct Delay: Decodable {
        let name: String
        let retry: Int
        let random: Double
        let expectMs: Int
    }

    struct Failure: Decodable {
        let failure: String
        let `class`: String
        let retryable: Bool

        var requestFailure: RequestFailure? {
            switch failure {
            case "offline": return .offline
            case "timedOut": return .timedOut
            case "cancelled": return .cancelled
            case "unreadableReply": return .unreadableReply
            default: return kind.map(RequestFailure.refused)
            }
        }

        var downloadFailure: DownloadFailure? {
            switch failure {
            case "transport": return .transport
            case "timedOut": return .timedOut
            case "cancelled": return .cancelled
            case "diskFull": return .diskFull
            case "ioFailure": return .ioFailure
            default: return status.map(DownloadFailure.status)
            }
        }

        private var kind: FailureKind? {
            switch failure.dropFirst("refused:".count) {
            case "timeout": return .timeout
            case "rateLimited": return .rateLimited
            case "server": return .server
            case "notFound": return .notFound
            case "unauthorized": return .unauthorized
            case "conflict": return .conflict
            case "rejected": return .rejected
            case "unknown": return .unknown
            default: return nil
            }
        }

        private var status: Int? {
            Int(failure.dropFirst("status:".count))
        }
    }

    let baseMs: Int
    let delays: [Delay]
    let requestFailures: [Failure]
    let downloadFailures: [Failure]
}

struct IDRepeat: Decodable {
    let unit: String
    let count: Int
}

struct NamesFile: Decodable {
    struct SafeID: Decodable {
        let id: String?
        let idRepeat: IDRepeat?
        let safe: Bool

        var value: String {
            if let id { return id }
            guard let idRepeat else { return "" }
            return String(repeating: idRepeat.unit, count: idRepeat.count)
        }
    }

    struct FileName: Decodable {
        let name: String
        let trackId: String
        let url: String
        let expect: String?
    }

    struct TrackIDOfFile: Decodable {
        let file: String
        let expect: String?
    }

    struct Unfinished: Decodable {
        let file: String
        let unfinished: Bool
    }

    let safeIds: [SafeID]
    let fileNames: [FileName]
    let trackIdOfFile: [TrackIDOfFile]
    let unfinished: [Unfinished]
}

struct IndexExpect: Decodable {
    let readable: Bool
    let owner: String?
    let statuses: [String: String]
    let dropped: Int

    init(from decoder: any Decoder) throws {
        let container = try decoder.container(keyedBy: Key.self)
        readable = try container.decode(Bool.self, forKey: .readable)
        owner = try container.decodeIfPresent(String.self, forKey: .owner)
        statuses =
            try container.decodeIfPresent([String: String].self, forKey: .statuses)
            ?? [:]
        dropped = try container.decodeIfPresent(Int.self, forKey: .dropped) ?? 0
    }

    private enum Key: String, CodingKey {
        case readable, owner, statuses, dropped
    }
}

struct IndexFile: Decodable {
    struct Narrow: Decodable {
        let name: String
        let document: RawJSON?
        let raw: String?
        let expect: IndexExpect

        /// The bytes of the saved file the case describes.
        var bytes: Data {
            if let raw { return Data(raw.utf8) }
            return document?.data ?? Data()
        }
    }

    struct Stale: Decodable {
        let kept: String?
        let expected: String?
        let stale: Bool
    }

    let narrow: [Narrow]
    let stale: [Stale]
}

/// Any JSON value, kept so it can be written out again as the file the case stands for.
struct RawJSON: Decodable {
    let data: Data

    init(from decoder: any Decoder) throws {
        let value = try AnyJSON(from: decoder)
        data = try JSONSerialization.data(withJSONObject: value.object, options: [.sortedKeys])
    }
}

private struct AnyJSON: Decodable {
    let object: Any

    init(from decoder: any Decoder) throws {
        let single = try decoder.singleValueContainer()
        if single.decodeNil() {
            object = NSNull()
        } else if let bool = try? single.decode(Bool.self) {
            object = bool
        } else if let int = try? single.decode(Int.self) {
            object = int
        } else if let double = try? single.decode(Double.self) {
            object = double
        } else if let string = try? single.decode(String.self) {
            object = string
        } else if let array = try? single.decode([AnyJSON].self) {
            object = array.map(\.object)
        } else {
            object = try single.decode([String: AnyJSON].self).mapValues(\.object)
        }
    }
}
