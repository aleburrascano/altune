import AltuneDownload
import AltuneTestCases
import Testing

private struct LifecycleCase: Decodable {
    struct Generated: Decodable {
        let type: EventShape.Kind
        let prefix: String
        let count: Int
    }

    struct Expect: Decodable {
        let dropped: Bool?
        let state: StateShape?
        let commands: [CommandShape]?
        let statusCount: Int?
        let statusesInclude: [String: StatusShape]?
        let statusesAbsent: [String]?
        let entryCount: Int?
        let entriesInclude: [String: Phase]?
        let entriesAbsent: [String]?
    }

    let name: String
    let state: StateShape?
    let events: [EventShape]?
    let generate: Generated?
    let expect: Expect

    func allEvents() throws -> [LifecycleEvent] {
        if let events { return events.map(\.event) }
        let generated = try #require(generate, "\(name)")
        let news: TrackNews =
            switch generated.type {
            case .completed: .completed
            case .failed: .failed(.unknown)
            default: throw UnreadableCase(what: "\(name): generates \(generated.type)")
            }
        return (0..<generated.count).map { .news(TrackID("\(generated.prefix)\($0)"), news) }
    }
}

private struct ListedCase: Decodable {
    struct Expect: Decodable {
        let dropped: Bool?
        let state: StateShape?
    }

    let name: String
    let state: StateShape
    let failedWhenAsked: [String]
    let listed: [EntryShape]
    let expect: Expect
}

private struct ListedCaseFile: Decodable {
    let listedCases: [ListedCase]
}

private struct AttemptCase: Decodable {
    struct Expect: Decodable {
        let phase: String
    }

    let name: String
    let events: [EventShape]
    let expect: Expect
}

private struct AttemptCaseFile: Decodable {
    let attemptCases: [AttemptCase]
}

@Suite(.timeLimit(.minutes(1)))
struct LifecycleTests {
    private let trackID = TrackID("t1")

    private func state(
        after events: [LifecycleEvent], from initial: LifecycleState = .empty
    ) -> LifecycleState {
        events.reduce(initial) { Lifecycle.next($0, $1)?.state ?? $0 }
    }

    @Test("every shared case steps the same")
    func shared() throws {
        let file = try TestCases.decode(CaseFile<LifecycleCase>.self, at: "download/lifecycle.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases { try check(test) }
    }

    private func check(_ test: LifecycleCase) throws {
        let events = try test.allEvents()
        let last = try #require(events.last, "\(test.name)")
        let before = state(after: events.dropLast(), from: test.state?.parsed ?? .empty)
        let step = Lifecycle.next(before, last)
        let expect = test.expect
        if expect.dropped == true {
            #expect(step == nil, "\(test.name)")
        } else if let want = expect.state {
            #expect(
                step?.state.byIDWithoutRefusals == want.parsed.byIDWithoutRefusals, "\(test.name)")
            #expect(step?.commands == expect.commands?.map(\.command), "\(test.name)")
        } else if let count = expect.statusCount {
            let tracks = try #require(step, "\(test.name)").state.byIDWithoutRefusals
            #expect(tracks.count == count, "\(test.name)")
            for (id, status) in try #require(expect.statusesInclude) {
                #expect(tracks[TrackID(id)]?.row?.hasAudio == (status == .ready), "\(id)")
            }
            for id in try #require(expect.statusesAbsent) { #expect(tracks[TrackID(id)] == nil) }
        } else {
            let state = try #require(step, "\(test.name)").state
            #expect(state.shown.count == expect.entryCount, "\(test.name)")
            for (id, phase) in try #require(expect.entriesInclude) {
                #expect(state.row(TrackID(id))?.phase == phase, "\(test.name) \(id)")
            }
            for id in try #require(expect.entriesAbsent) { #expect(state.row(TrackID(id)) == nil) }
        }
    }

    @Test("every shared case of the server's list of running songs steps the same")
    func sharedListed() throws {
        let file = try TestCases.decode(ListedCaseFile.self, at: "download/lifecycle.json")
        #expect(!file.listedCases.isEmpty)
        for test in file.listedCases {
            let tracks = try test.listed.map { entry in
                ListedTrack(
                    id: TrackID(entry.trackId),
                    phase: try #require(InFlightPhase(rawValue: entry.phase.rawValue)),
                    names: TrackNames(title: entry.title, artist: entry.artist))
            }
            let failed = Set(test.failedWhenAsked.map { TrackID($0) })

            let step = Lifecycle.next(test.state.parsed, .listed(tracks, failedWhenAsked: failed))

            #expect(
                step?.state.byIDWithoutRefusals == test.expect.state?.parsed.byIDWithoutRefusals,
                "\(test.name)")
            #expect((step == nil) == (test.expect.dropped == true), "\(test.name)")
            #expect(step?.commands.isEmpty != false, "\(test.name)")
        }
    }

    @Test("every shared case of news that names its attempt ends the same")
    func sharedAttempts() throws {
        let file = try TestCases.decode(AttemptCaseFile.self, at: "download/lifecycle.json")
        #expect(!file.attemptCases.isEmpty)
        for test in file.attemptCases {
            let shown = state(after: test.events.map(\.event)).row(trackID)?.phase.rawValue
            #expect(shown ?? "none" == test.expect.phase, "\(test.name)")
        }
    }

    @Test("a newer attempt of an ended song stops its timer and keeps its title")
    func newerAttempt() throws {
        let names = TrackNames(title: "First Light", artist: "Ada Artist")
        let ended = state(after: [
            .news(trackID, .started(names), attempt: Attempt(1)),
            .news(trackID, .completed, attempt: Attempt(1)),
        ])

        let step = try #require(
            Lifecycle.next(
                ended, .news(trackID, .progressed(.downloading, .unknown), attempt: Attempt(2))))

        #expect(step.commands == [.stop(trackID)])
        #expect(step.state.row(trackID)?.phase == .downloading)
        #expect(step.state.row(trackID)?.names == names)
    }

    @Test("a song keeps its attempt when the server lists it, also when that clears a failure")
    func listedKeepsAttempt() {
        let listed = ListedTrack(id: trackID, phase: .finishing, names: .unknown)
        for before in [TrackNews.started(.unknown), .failed(.downloadFailed)] {
            let shown = state(after: [
                .news(trackID, before, attempt: Attempt(3)),
                .listed([listed], failedWhenAsked: [trackID]),
            ])

            #expect(shown.row(trackID)?.phase == .finishing)
            let older = LifecycleEvent.news(trackID, .failed(.downloadFailed), attempt: Attempt(2))
            #expect(Lifecycle.next(shown, older) == nil)
        }
    }

    @Test("a deleted song takes its attempt along")
    func deletedForgets() {
        let after = state(after: [
            .news(trackID, .started(.unknown), attempt: Attempt(3)),
            .news(trackID, .deleted),
            .news(trackID, .started(.unknown), attempt: Attempt(1)),
        ])

        #expect(after.row(trackID)?.phase == .finding)
    }

    @Test("a retry is accepted, whatever number the server sent before", arguments: [nil, Int.max])
    func acceptedAfter(number: Int?) {
        let after = state(after: [
            .news(trackID, .failed(.downloadFailed), attempt: Attempt(number)),
            .retry(trackID, .sent), .retry(trackID, .accepted),
        ])

        #expect(after.row(trackID)?.phase == .finding)
    }

    @Test("a dismissed song stays away when its failure is sent again, however many songs run")
    func dismissedStaysAway() {
        let others = (0..<300).map { LifecycleEvent.news(TrackID("run\($0)"), .started(.unknown)) }
        let failure = LifecycleEvent.news(trackID, .failed(.downloadFailed))

        let after = state(after: [failure] + others + [.dismissed(trackID), failure])

        #expect(after.row(trackID) == nil)
    }

    @Test("at most 256 finished songs are listed, and no running or failed one leaves for them")
    func finishedLimit() {
        let running = TrackID("running")
        let first = [
            LifecycleEvent.news(running, .started(.unknown)),
            .news(trackID, .failed(.downloadFailed)),
        ]
        let finished = (0..<300).map { LifecycleEvent.news(TrackID("f\($0)"), .completed) }

        let after = state(after: first + finished)

        #expect(after.shown.count == 258)
        #expect(after.row(running)?.phase == .finding)
        #expect(after.row(trackID)?.phase == .failed)
        #expect(after.row(TrackID("f43")) == nil)
        #expect(after.row(TrackID("f44"))?.phase == .finishing)
    }

    @Test("the list keeps the order songs first appeared in, and a removed one leaves it")
    func order() {
        let started = ["b", "a", "c"].map { LifecycleEvent.news(TrackID($0), .started(.unknown)) }
        let progressed = LifecycleEvent.news(TrackID("b"), .progressed(.downloading, .unknown))

        let all = state(after: started + [progressed])
        let some = state(after: [.news(TrackID("b"), .deleted)], from: all)

        #expect(all.shown.map(\.trackID.value) == ["b", "a", "c"])
        #expect(some.shown.map(\.trackID.value) == ["a", "c"])
    }
}
