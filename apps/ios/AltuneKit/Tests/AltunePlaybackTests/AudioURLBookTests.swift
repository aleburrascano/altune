import AltunePlayback
import AltunePlaybackTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct AudioURLBookTests {
    private func book(_ rig: Rig) -> AudioURLBook {
        AudioURLBook(server: rig.urls, clock: rig.wall, timers: rig.time)
    }

    private func settle() async {
        for _ in 0..<50 { await Task.yield() }
    }

    @Test("a url is asked for once, then held, and says it was not ready in time")
    func takeAndHold() async throws {
        let rig = Rig()
        let book = book(rig)

        let first = try await book.take("a")
        #expect(first.url.absoluteString == "https://audio.altune.test/a.m4a")
        #expect(!first.prefetched)
        let second = try await book.take("a")
        #expect(second.prefetched)
        #expect(await rig.urls.log.calls == [["a"]])
    }

    @Test("a track asked for while its url is on the way shares the request")
    func shares() async throws {
        let rig = Rig()
        let gate = Gate()
        await rig.urls.onResolve { ids in
            await gate.pass()
            return .success(Rig.batch(ids))
        }
        let book = book(rig)
        book.warm(["a"])
        try await rig.urls.log.waitForCalls(1)

        async let taken = book.take("a")
        await settle()
        await gate.open()

        #expect(try await taken.prefetched)
        #expect(await rig.urls.log.calls == [["a"]])
    }

    @Test("warming asks for the tracks it does not hold, at most 25 at a time")
    func warmBatches() async throws {
        let rig = Rig()
        let book = book(rig)
        let ids = (0..<40).map { "t\($0)" }
        book.warm(Array(ids.prefix(3)))
        try await rig.urls.log.waitForCalls(1)
        await settle()

        book.warm(ids)
        try await rig.urls.log.waitForCalls(2)
        let calls = await rig.urls.log.calls
        #expect(calls[0] == ["t0", "t1", "t2"])
        #expect(calls[1].count == 22)
        #expect(calls[1].first == "t3")
        #expect(calls[1].last == "t24")
    }

    @Test("a url within five minutes of expiring is asked for again")
    func refreshesBeforeExpiry() async throws {
        let rig = Rig()
        let book = book(rig)
        _ = try await book.take("a")
        rig.wall.advance(by: Rig.urlLifetime - 301)
        #expect(try await book.take("a").prefetched)

        rig.wall.advance(by: 2)
        let again = try await book.take("a")
        #expect(!again.prefetched)
        #expect(await rig.urls.log.calls == [["a"], ["a"]])
    }

    @Test("held urls for the tracks on screen are refreshed by a timer before they expire")
    func refreshTimer() async throws {
        let rig = Rig()
        let book = book(rig)
        book.warm(["a"])
        try await rig.urls.log.waitForCalls(1)
        await settle()

        rig.wall.advance(by: Rig.urlLifetime - 300)
        rig.time.advance(byMs: (Int(Rig.urlLifetime) - 300) * 1_000)
        try await rig.urls.log.waitForCalls(2)
        #expect(await rig.urls.log.calls == [["a"], ["a"]])
    }

    @Test("forget makes the next take ask again")
    func forget() async throws {
        let rig = Rig()
        let book = book(rig)
        _ = try await book.take("a")
        book.forget("a")
        _ = try await book.take("a")
        #expect(await rig.urls.log.calls.count == 2)
    }

    @Test("a refused request is thrown to the caller, and the next take tries again")
    func failure() async throws {
        let rig = Rig()
        await rig.urls.onResolve { _ in .failure(.refused(.rateLimited)) }
        let book = book(rig)
        await #expect(throws: RequestFailure.refused(.rateLimited)) { try await book.take("a") }

        await rig.urls.onResolve { ids in .success(Rig.batch(ids)) }
        #expect(try await book.take("a").url.absoluteString.hasSuffix("a.m4a"))
    }

    @Test("a reply without the asked-for track says it could not be found")
    func missing() async {
        let rig = Rig()
        await rig.urls.onResolve { _ in .success(AudioURLBatch(urls: [], prefetchEnabled: true)) }
        let book = book(rig)
        await #expect(throws: RequestFailure.refused(.notFound)) { try await book.take("a") }
    }

    @Test("the server can switch early work off")
    func prefetchSwitch() async throws {
        let rig = Rig()
        await rig.urls.onResolve { ids in .success(Rig.batch(ids, prefetch: false)) }
        let book = book(rig)
        #expect(book.allowsPrefetch)
        _ = try await book.take("a")
        #expect(!book.allowsPrefetch)
    }

    @Test("an answer that arrives after clear is not kept for the next person")
    func clearDropsLateAnswers() async throws {
        let rig = Rig()
        let gate = Gate()
        await rig.urls.onResolve { ids in
            await gate.pass()
            return .success(Rig.batch(ids, prefetch: false))
        }
        let book = book(rig)
        book.warm(["a"])
        try await rig.urls.log.waitForCalls(1)

        book.clear()
        await gate.open()
        await settle()

        #expect(book.allowsPrefetch)
        await rig.urls.onResolve { ids in .success(Rig.batch(ids)) }
        #expect(!(try await book.take("a").prefetched))
    }
}
