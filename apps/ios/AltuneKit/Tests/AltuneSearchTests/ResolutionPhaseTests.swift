import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite("A detail page's hit is looked up, found, missing or failed", .timeLimit(.minutes(1)))
struct ResolutionPhaseTests {
    private let track = Fixture.track("t1")

    private func target() throws -> DetailTarget {
        try #require(DetailTarget(hit: track))
    }

    @Test("a found hit is ready, and a lookup that finds none keeps a ready hit")
    func found() throws {
        let page = Fixture.page([Fixture.album("a1"), track])

        #expect(try target().found(in: page) == track)
        #expect(ResolutionPhase.loading.after(track) == .ready(track))
        #expect(ResolutionPhase.loading.after(nil) == .missing)
        #expect(ResolutionPhase.ready(track).after(nil) == .ready(track))
    }

    @Test("a failure shows only while no hit is ready, and a cancelled one changes nothing")
    func failed() {
        let reason = RequestFailure.offline.reason

        #expect(
            ResolutionPhase.loading.after(.offline)
                == .failed(Strings.Search.Load.failed(reason: reason)))
        #expect(ResolutionPhase.ready(track).after(.offline) == .ready(track))
        #expect(ResolutionPhase.loading.after(.cancelled) == .loading)
    }

    @Test("the lookup asks for the target's kind, and an unsearchable target asks nothing")
    func lookup() throws {
        let request = try #require(try target().lookupRequest)

        #expect(request.kinds == [.track])
        #expect(request.limit == DetailTarget.lookupLimit)
        let blank = DetailTarget(kind: .track, source: Fixture.source("t1"), query: "")
        #expect(blank.lookupRequest == nil)
    }
}
