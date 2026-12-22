import AltuneSearch
import Testing

@Suite("A heart shows on or off as its add or remove lands")
struct HeartTests {
    @Test("a heart shown on or off adds or drops its key")
    func heartKeys() {
        let first = FavoriteKey("a")
        let second = FavoriteKey("b")
        #expect(FavoriteShown.keys(nil, showing: first, isOn: true) == [first])
        #expect(FavoriteShown.keys([first, second], showing: first, isOn: false) == [second])
        #expect(FavoriteShown.keys(nil, showing: first, isOn: false) == [])
        #expect(FavoriteShown.isOn(first, in: [first]))
        #expect(!FavoriteShown.isOn(second, in: [first]))
        #expect(!FavoriteShown.isOn(nil, in: [first]))
        #expect(!FavoriteShown.isOn(first, in: nil))
    }

    @Test(
        "a heart add shows on first, then on unless full, off on failure; a remove shows off first only when asked"
    )
    func heartWrites() {
        #expect(HeartWrite.add.shownFirst == true)
        #expect(HeartWrite.add.shown(after: .added))
        #expect(!HeartWrite.add.shown(after: .full))
        #expect(HeartWrite.add.shownOnFailure == false)
        #expect(HeartWrite.remove(showsFirst: true).shownFirst == false)
        #expect(HeartWrite.remove(showsFirst: true).shownOnFailure == true)
        #expect(HeartWrite.remove(showsFirst: false).shownFirst == nil)
        #expect(HeartWrite.remove(showsFirst: false).shownOnFailure == nil)
        #expect(!HeartWrite.remove(showsFirst: false).shown(after: nil))
        #expect(
            FavoriteShown.keys([FavoriteKey("a")], showing: FavoriteKey("b"), isOn: nil) == [
                FavoriteKey("a")
            ])
        #expect(FavoriteShown.keys(nil, showing: FavoriteKey("b"), isOn: nil) == nil)
    }
}
