import AltuneSearch
import Testing

@Suite("A read watch ends once its place holds enough waiting reads", .timeLimit(.minutes(1)))
struct ReadWatchesTests {
    @Test("a watch whose place already holds enough waiting reads is never kept")
    func metAtOnce() {
        var watches = ReadWatches<String>()

        let watch = watches.watch(for: 2, at: "reload", waiting: 2)
        let met = watches.removeMet { _ in 2 }

        #expect(watch == nil)
        #expect(met == [])
    }

    @Test("a watch ends when its place first holds its count, and ends only once")
    func endsOnce() throws {
        var watches = ReadWatches<String>()
        let asked = watches.watch(for: 2, at: "reload", waiting: 1)
        let watch = try #require(asked)

        let short = watches.removeMet { _ in 1 }
        let reached = watches.removeMet { _ in 2 }
        let again = watches.removeMet { _ in 3 }

        #expect(short == [])
        #expect(reached == [watch])
        #expect(again == [])
    }

    @Test("a watch counts only the reads waiting at its own place")
    func ownPlaceOnly() throws {
        var watches = ReadWatches<String>()
        let reloadAsked = watches.watch(for: 2, at: "reload", waiting: 0)
        let saveAsked = watches.watch(for: 1, at: "save", waiting: 0)
        let reload = try #require(reloadAsked)
        let save = try #require(saveAsked)

        let first = watches.removeMet { $0 == "save" ? 2 : 0 }
        let second = watches.removeMet { _ in 2 }

        #expect(first == [save])
        #expect(second == [reload])
    }
}
