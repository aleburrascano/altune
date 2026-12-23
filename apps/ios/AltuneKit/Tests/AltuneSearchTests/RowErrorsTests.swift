import AltuneSearch
import AltuneSearchTesting
import Testing

@Suite("A row's errors keep one message per action, and the latest shows", .timeLimit(.minutes(1)))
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
        let first = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "First", subtitle: nil, imageURL: nil))
        let second = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Second", subtitle: nil, imageURL: nil))
        let both = FavoritesView(list: FavoriteList(entries: [first, second], total: 2))
        var errors = RowErrors()

        errors.set(.favorite(first.key), "first")
        errors.set(.favorite(second.key), "second")
        #expect(errors.latest(listed: both) == "second")
        errors.set(.favorite(first.key), "again")

        #expect(errors.latest(listed: both) == "again")
        #expect(errors.message(for: .favorite(second.key)) == "second")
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

    @Test("a favourite's failure shows only while its entry is listed")
    func favoriteFailureNeedsItsEntry() {
        let kept = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Kept", subtitle: nil, imageURL: nil))
        let gone = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Gone", subtitle: nil, imageURL: nil))
        var errors = RowErrors()
        errors.set(.favorite(kept.key), "Couldn't remove Kept.")
        errors.set(.favorite(gone.key), "Couldn't remove Gone.")

        let both = FavoritesView(list: FavoriteList(entries: [kept, gone], total: 2))
        let one = FavoritesView(list: FavoriteList(entries: [kept], total: 1))
        let none = FavoritesView(list: FavoriteList(entries: [], total: 0))
        #expect(errors.latest(listed: both) == "Couldn't remove Gone.")
        #expect(errors.latest(listed: one) == "Couldn't remove Kept.")
        #expect(errors.latest(listed: none) == nil)
        #expect(errors.latest(listed: nil) == nil)
    }

    @Test("a read that no longer lists a favourite drops its failure, and keeps the others")
    func unlistedFavoriteFailureDropped() {
        var errors = RowErrors()
        errors.set(.favorite("kept"), "Couldn't remove Kept.")
        errors.set(.favorite("gone"), "Couldn't remove Gone.")
        errors.set(.save("s1"), "Couldn't save.")

        errors.keepFavorites(after: .read(listed: ["kept"], answering: ["kept", "gone"]))

        #expect(errors.message(for: .favorite("kept")) == "Couldn't remove Kept.")
        #expect(errors.message(for: .favorite("gone")) == nil)
        #expect(errors.message(for: .save("s1")) == "Couldn't save.")
    }

    @Test("a write that succeeds on a favourite drops its failure, and keeps the others")
    func writtenFavoriteFailureDropped() {
        var errors = RowErrors()
        errors.set(.favorite("kept"), "Couldn't remove Kept.")
        errors.set(.favorite("written"), "Couldn't remove Written.")
        errors.set(.save("s1"), "Couldn't save.")

        errors.keepFavorites(after: .wrote("written"))

        #expect(errors.message(for: .favorite("kept")) == "Couldn't remove Kept.")
        #expect(errors.message(for: .favorite("written")) == nil)
        #expect(errors.message(for: .save("s1")) == "Couldn't save.")
    }

    @Test("a read that does not answer for a favourite keeps its failure though it leaves it out")
    func unansweredFavoriteFailureKept() {
        var errors = RowErrors()
        errors.set(.favorite("older"), "Couldn't remove Older.")
        errors.set(.favorite("gone"), "Couldn't remove Gone.")

        errors.keepFavorites(after: .read(listed: [], answering: ["gone"]))

        #expect(errors.message(for: .favorite("older")) == "Couldn't remove Older.")
        #expect(errors.message(for: .favorite("gone")) == nil)
        #expect(errors.favoriteKeys == ["older"])
    }

    @Test("a read clears a save message only when a failed read put it there")
    func readClearsReadFailure() {
        let key = Fixture.track("t1").saveKey
        var errors = RowErrors()
        errors.set(.save(key), "save failed")
        errors.clearReadFailure(key)
        #expect(errors.message(for: .save(key)) == "save failed")
        errors.setReadFailure(key, "read failed")
        errors.clearReadFailure(key)
        #expect(errors.message(for: .save(key)) == nil)
        errors.setReadFailure(key, nil)
        #expect(errors.message(for: .save(key)) == nil)
        errors.setReadFailure(key, "read failed")
        errors.set(.save(key), "save failed")
        errors.clearReadFailure(key)
        #expect(errors.message(for: .save(key)) == "save failed")
    }
}
