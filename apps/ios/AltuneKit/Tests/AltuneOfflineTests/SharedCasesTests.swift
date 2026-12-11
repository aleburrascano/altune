import AltuneOffline
import AltuneShared
import Foundation
import Testing

/// The rules of offline downloads, read from `Cases/*.json` in this test target. They are not in
/// `packages/test-cases` because that folder holds only what both clients run, and the web has no
/// offline downloads.
@Suite(.timeLimit(.minutes(1)))
struct SharedCasesTests {
    @Test("the offline case directory holds the four case files")
    func files() throws {
        #expect(
            try OfflineCases.fileNames() == [
                "index.json", "limits.json", "names.json", "retry.json",
            ])
    }

    @Test("the standard limits are the shared ones")
    func standardLimits() throws {
        let file = try OfflineCases.decode(LimitsFile.self, at: "limits.json")
        let standard = file.standard
        let limits = OfflineLimits.standard
        #expect(limits.maxPinnedBytes == standard.maxPinnedBytes)
        #expect(limits.minFreeBytes == standard.minFreeBytes)
        #expect(limits.maxAttempts == standard.maxAttempts)
        #expect(limits.retryBaseMs == standard.retryBaseMs)
        #expect(limits.downloadTimeoutSeconds == standard.downloadTimeoutSeconds)
        #expect(limits.maxConcurrentDownloads == standard.maxConcurrentDownloads)
    }

    @Test("every shared storage case says full or not the same")
    func storageFull() throws {
        let file = try OfflineCases.decode(LimitsFile.self, at: "limits.json")
        #expect(!file.storageFull.isEmpty)
        for test in file.storageFull {
            let full = StorageRules.isFull(
                pinnedBytes: test.pinnedBytes, freeBytes: test.freeBytes, limits: .standard)
            #expect(full == test.full, "\(test.name)")
        }
    }

    @Test("every shared retry delay is the same")
    func delays() throws {
        let file = try OfflineCases.decode(RetryFile.self, at: "retry.json")
        #expect(!file.delays.isEmpty)
        for test in file.delays {
            let delay = RetrySchedule.delayMs(
                retry: test.retry, random: test.random, baseMs: file.baseMs)
            #expect(delay == test.expectMs, "\(test.name)")
        }
    }

    @Test("every shared request failure is classed the same")
    func requestFailures() throws {
        let file = try OfflineCases.decode(RetryFile.self, at: "retry.json")
        #expect(!file.requestFailures.isEmpty)
        for test in file.requestFailures {
            let failure = try #require(test.requestFailure, "\(test.failure)")
            let attempt = AttemptFailure(failure)
            #expect(attempt.rawValue == test.class, "\(test.failure)")
            #expect(attempt.isRetryable == test.retryable, "\(test.failure)")
        }
    }

    @Test("every shared download failure is classed the same")
    func downloadFailures() throws {
        let file = try OfflineCases.decode(RetryFile.self, at: "retry.json")
        #expect(!file.downloadFailures.isEmpty)
        for test in file.downloadFailures {
            let failure = try #require(test.downloadFailure, "\(test.failure)")
            let attempt = AttemptFailure(failure)
            #expect(attempt.rawValue == test.class, "\(test.failure)")
            #expect(attempt.isRetryable == test.retryable, "\(test.failure)")
        }
    }

    @Test("every shared id, file name and unfinished case is the same")
    func names() throws {
        let file = try OfflineCases.decode(NamesFile.self, at: "names.json")
        for test in file.safeIds {
            #expect(PinnedNames.isSafeID(test.value) == test.safe, "\(test.value.prefix(20))")
        }
        for test in file.fileNames {
            let name = PinnedNames.fileName(trackID: test.trackId, url: test.url)
            #expect(name == test.expect, "\(test.name)")
        }
        for test in file.trackIdOfFile {
            #expect(PinnedNames.trackID(ofFile: test.file) == test.expect, "\(test.file)")
        }
        for test in file.unfinished {
            #expect(PinnedNames.isUnfinished(test.file) == test.unfinished, "\(test.file)")
        }
        #expect(!file.safeIds.isEmpty && !file.fileNames.isEmpty)
    }

    @Test("every shared index case reads the same")
    func narrow() throws {
        let file = try OfflineCases.decode(IndexFile.self, at: "index.json")
        #expect(!file.narrow.isEmpty)
        for test in file.narrow {
            let decoded = PinIndexCodec.decode(test.bytes)
            guard test.expect.readable else {
                #expect(decoded == nil, "\(test.name)")
                continue
            }
            let read = try #require(decoded, "\(test.name)")
            #expect(read.index.owner == test.expect.owner, "\(test.name)")
            #expect(read.dropped == test.expect.dropped, "\(test.name)")
            let statuses = read.index.entries.mapValues(\.status.rawValue)
            #expect(statuses == test.expect.statuses, "\(test.name)")
        }
    }

    @Test("every shared version case says stale or not the same")
    func stale() throws {
        let file = try OfflineCases.decode(IndexFile.self, at: "index.json")
        #expect(!file.stale.isEmpty)
        for test in file.stale {
            let stale = VersionRule.isStale(kept: test.kept, expected: test.expected)
            #expect(stale == test.stale, "\(test.kept ?? "nil") vs \(test.expected ?? "nil")")
        }
    }

    @Test("an index written comes back as it was")
    func roundTrip() throws {
        let entries: [String: PinnedEntry] = [:]
        let data = try #require(PinIndexCodec.encode(PinIndex(owner: "u1", entries: entries)))
        #expect(PinIndexCodec.decode(data)?.index == PinIndex(owner: "u1", entries: entries))
    }
}
