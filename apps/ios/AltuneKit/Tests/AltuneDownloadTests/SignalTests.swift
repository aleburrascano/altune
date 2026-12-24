import AltuneDownload
import AltuneShared
import AltuneTestCases
import Testing

private struct SignalCase: Decodable {
    struct Expect: Decodable {
        let recognised: Bool
        let lifecycle: EventShape?
        let libraryChanged: Bool
    }

    let name: String
    let frame: FrameShape
    let expect: Expect
}

extension Signal {
    fileprivate var lifecycle: LifecycleEvent? {
        switch self {
        case .news(let id, .failed): .news(id, .failed(.unknown))
        case .news(let id, let news): .news(id, news)
        case .unknown, .ignored, .eventsLost, .library: nil
        }
    }

    fileprivate var changesLibrary: Bool {
        switch self {
        case .unknown, .ignored: false
        case .eventsLost, .library: true
        case .news(_, let news): news.changesLibrary
        }
    }
}

@Suite(.timeLimit(.minutes(1)))
struct SignalTests {
    @Test("every shared signal case reads the same")
    func shared() throws {
        let file = try TestCases.decode(CaseFile<SignalCase>.self, at: "download/signals.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let signal = Signal(test.frame.parsed)
            #expect((signal != .unknown) == test.expect.recognised, "\(test.name)")
            #expect(signal.lifecycle == test.expect.lifecycle?.event, "\(test.name)")
            #expect(signal.changesLibrary == test.expect.libraryChanged, "\(test.name)")
        }
    }

    @Test("a failed download brings the server's reason, and an unknown one when it sends none")
    func reason() {
        func signal(_ data: [String: JSONValue]) -> Signal {
            Signal(ServerFrame(id: "1", event: "track_acquisition_failed", data: data))
        }

        #expect(
            signal(["track_id": .string("t1"), "reason": .string("storage_failed: disk full")])
                == .news(TrackID("t1"), .failed(.storageFailed)))
        #expect(
            signal(["track_id": .string("t1"), "reason": .bool(false)])
                == .news(TrackID("t1"), .failed(.unknown)))
    }

    @Test("a resync says that events were lost")
    func resync() {
        #expect(Signal(ServerFrame(id: "5", event: "resync", data: [:])) == .eventsLost)
    }
}
