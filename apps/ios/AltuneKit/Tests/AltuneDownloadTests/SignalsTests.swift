import AltuneAPI
import AltuneDownload
import AltuneShared
import AltuneTestCases
import Foundation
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

private struct LostCase: Decodable {
    struct Expect: Decodable {
        let isLost: Bool
    }

    let name: String
    let frame: FrameShape
    let expect: Expect
}

private struct AttemptCase: Decodable {
    let name: String
    let attempt: JSONValue
    let expect: Int?
}

private struct ExtraCaseFile: Decodable {
    let lostCases: [LostCase]
    let attemptCases: [AttemptCase]
}

extension Signal {
    fileprivate var lifecycle: LifecycleEvent? {
        switch self {
        case .news(let id, .failed, let attempt): .news(id, .failed(.unknown), attempt: attempt)
        case .news(let id, let news, let attempt): .news(id, news, attempt: attempt)
        case .unknown, .ignored, .eventsLost, .library: nil
        }
    }

    fileprivate var changesLibrary: Bool {
        switch self {
        case .unknown, .ignored: false
        case .eventsLost, .library: true
        case .news(_, let news, _): news.changesLibrary
        }
    }
}

@Suite(.timeLimit(.minutes(1)))
struct SignalsTests {
    private typealias Schema = Components.Schemas

    private static let events: [String] = [
        Schema.ResyncFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionStartedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionProgressFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionCompletedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionFailedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackReplaceFailedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackDeletedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAddedToLibraryFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAddedToPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TracksAddedToPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackRemovedFromPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TracksRemovedFromPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistCreatedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistDeletedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistRenamedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistReorderedFrame.EventPayload.allCases.map(\.rawValue),
    ].flatMap(\.self)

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

    @Test("every shared case says the same about which frames are lost news")
    func lost() throws {
        let file = try TestCases.decode(ExtraCaseFile.self, at: "download/signals.json")
        #expect(!file.lostCases.isEmpty)
        for test in file.lostCases {
            let isLost = Signal(test.frame.parsed) == .eventsLost
            #expect(isLost == test.expect.isLost, "\(test.name)")
        }
    }

    @Test(
        "every shared case reads the same attempt from a start and from each end",
        arguments: [
            ("track_acquisition_started", TrackNews.started(.unknown)),
            ("track_acquisition_completed", .completed),
            ("track_acquisition_failed", .failed(.unknown)),
            ("track_replace_failed", .replaceFailed),
        ])
    func attempts(event: String, news: TrackNews) throws {
        let file = try TestCases.decode(ExtraCaseFile.self, at: "download/signals.json")
        #expect(!file.attemptCases.isEmpty)
        for test in file.attemptCases {
            let data = ["track_id": .string("t1"), "attempt": test.attempt]
            let signal = Signal(ServerFrame(id: "1", event: event, data: data))
            #expect(signal == .news("t1", news, attempt: Attempt(test.expect)), "\(test.name)")
        }
    }

    @Test("a failed download brings the server's reason, and an unknown one when it sends none")
    func reason() throws {
        let payload = Schema.TrackAcquisitionFailed(
            reason: "storage_failed: disk full", trackId: "t1")
        let sent = try JSONDecoder().decode(
            [String: JSONValue].self, from: Data(WireBody.encoded(payload).utf8))
        func signal(_ data: [String: JSONValue]) -> Signal {
            Signal(ServerFrame(id: "1", event: "track_acquisition_failed", data: data))
        }

        #expect(signal(sent) == .news("t1", .failed(.storageFailed)))
        #expect(
            signal(sent.filter { $0.key != "reason" }) == .news("t1", .failed(.unknown)))
    }

    @Test("every event of the server's contract means something", arguments: events)
    func event(name: String) {
        #expect(Signal(ServerFrame(id: "1", event: name, data: [:])) != .unknown)
    }

    @Test("a resync says that events were lost")
    func resync() {
        #expect(Signal(ServerFrame(id: "5", event: "resync", data: [:])) == .eventsLost)
    }
}
