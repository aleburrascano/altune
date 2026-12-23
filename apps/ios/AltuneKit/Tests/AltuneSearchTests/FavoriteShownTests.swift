import AltuneSearch
import Testing

@Suite("A heart shows on only for a key shown as favourited", .timeLimit(.minutes(1)))
struct FavoriteShownTests {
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
}
