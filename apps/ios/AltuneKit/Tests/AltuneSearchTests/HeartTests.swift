import AltuneSearch
import Testing

@Suite("A heart shows on or off as its add or remove lands", .timeLimit(.minutes(1)))
struct HeartTests {
    @Test("a heart shown on or off adds or drops its key, and one shown neither changes nothing")
    func heartKeys() {
        let first = FavoriteKey("a")
        let second = FavoriteKey("b")
        #expect(FavoriteShown.keys(nil, showing: first, isOn: true) == [first])
        #expect(FavoriteShown.keys([first, second], showing: first, isOn: false) == [second])
        #expect(FavoriteShown.keys(nil, showing: first, isOn: false) == [])
        #expect(FavoriteShown.keys([first], showing: second, isOn: nil) == [first])
        #expect(FavoriteShown.keys(nil, showing: second, isOn: nil) == nil)
        #expect(FavoriteShown.isOn(first, in: [first]))
        #expect(!FavoriteShown.isOn(second, in: [first]))
        #expect(!FavoriteShown.isOn(nil, in: [first]))
        #expect(!FavoriteShown.isOn(first, in: nil))
    }

    @Test(
        "a heart add shows on first, then on unless full, off on failure; a remove from a row shows off first, one from the list does not"
    )
    func heartWrites() {
        #expect(HeartWrite.add.shownFirst == true)
        #expect(HeartWrite.add.shown(after: .added))
        #expect(!HeartWrite.add.shown(after: .full))
        #expect(HeartWrite.add.shownOnFailure == false)
        #expect(HeartWrite.removeFromRow.shownFirst == false)
        #expect(HeartWrite.removeFromRow.shownOnFailure == true)
        #expect(HeartWrite.removeFromList.shownFirst == nil)
        #expect(HeartWrite.removeFromList.shownOnFailure == nil)
        #expect(!HeartWrite.removeFromList.shown(after: nil))
    }
}
