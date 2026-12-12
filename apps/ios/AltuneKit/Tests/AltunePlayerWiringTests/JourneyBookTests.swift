import AltunePlayerWiring
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct JourneyBookTests {
    @Test("a held value is taken once")
    func takeOnce() {
        let book = JourneyBook<Int>()
        book.hold(1, key: "a")

        #expect(book.contains("a"))
        #expect(book.take("a") == 1)
        #expect(book.take("a") == nil)
    }

    @Test("holding past the capacity drops the oldest first")
    func evictsOldest() {
        let book = JourneyBook<Int>()
        for index in 0..<(JourneyBook<Int>.capacity + 2) {
            book.hold(index, key: "k\(index)")
        }

        #expect(book.count == JourneyBook<Int>.capacity)
        #expect(book.take("k0") == nil)
        #expect(book.take("k1") == nil)
        #expect(book.take("k2") == 2)
    }

    @Test("holding a key again replaces it and makes it the newest")
    func replaces() {
        let book = JourneyBook<Int>()
        book.hold(1, key: "a")
        for index in 0..<(JourneyBook<Int>.capacity - 1) {
            book.hold(index, key: "k\(index)")
        }
        book.hold(9, key: "a")
        book.hold(0, key: "extra")

        #expect(book.take("a") == 9)
        #expect(book.take("k0") == nil)
    }

    @Test("clear forgets everything")
    func clears() {
        let book = JourneyBook<Int>()
        book.hold(1, key: "a")
        book.clear()
        book.hold(2, key: "b")

        #expect(book.count == 1)
        #expect(book.take("a") == nil)
    }
}
