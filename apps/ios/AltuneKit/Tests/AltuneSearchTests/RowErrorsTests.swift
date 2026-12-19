import AltuneSearch
import AltuneSearchTesting
import Testing

@Suite("A row's errors keep one message per action, and the latest shows")
struct RowErrorsTests {
    @Test("a message is kept for its action until that action clears it")
    func messagePerAction() {
        var errors = RowErrors()

        errors.set(.save("s1"), "Couldn't save.")
        errors.set(.favorite("f1"), "Couldn't favourite.")
        errors.set(.save("s1"), nil)

        #expect(errors.message(for: .save("s1")) == nil)
        #expect(errors.message(for: .favorite("f1")) == "Couldn't favourite.")
    }

    @Test(
        "a row shows its save message over its favourite message, and its favourite message alone")
    func rowMessage() {
        var errors = RowErrors()

        errors.set(.favorite("f1"), "Couldn't favourite.")
        #expect(errors.message(save: "s1", favorite: "f1") == "Couldn't favourite.")
        #expect(errors.message(save: "s1", favorite: nil) == nil)
        errors.set(.save("s1"), "Couldn't save.")
        #expect(errors.message(save: "s1", favorite: "f1") == "Couldn't save.")
    }

    @Test("the latest message shows, and setting an action again makes it the latest")
    func latestShows() {
        var errors = RowErrors()

        errors.set(.save("s1"), "first")
        errors.set(.favoriteList, "second")
        #expect(errors.latest == "second")
        errors.set(.save("s1"), "again")

        #expect(errors.latest == "again")
        #expect(errors.message(for: .favoriteList) == "second")
    }

    @Test("two sets of errors are equal when they hold the same messages in the same order")
    func equality() {
        var left = RowErrors()
        var right = RowErrors()
        left.set(.save("s1"), "a")
        left.set(.favoriteList, "b")
        right.set(.favoriteList, "b")
        right.set(.save("s1"), "a")

        #expect(left != right)
        right.set(.favoriteList, "b")
        #expect(left == right)
    }
}
