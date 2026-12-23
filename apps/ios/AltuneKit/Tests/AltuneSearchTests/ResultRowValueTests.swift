import AltuneSearch
import Foundation
import Testing

@Suite("A result row says what can be done with its hit", .timeLimit(.minutes(1)))
struct ResultRowValueTests {
    private func row(
        _ hit: Hit, saveState: SaveState = .add, isOn: Bool = false, isBusy: Bool = false
    ) -> ResultRowValue {
        ResultRowValue(hit: hit, at: 0) { row in
            row.saveState = saveState
            row.favorite = FavoriteMark(isOn: isOn, isBusy: isBusy)
        }
    }

    @Test("a saved track plays, and a track not saved offers a preview")
    func playOrPreview() {
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        let plain = Fixture.track("t2", preview: true)

        #expect(row(ready).play?.text == "Play")
        #expect(row(plain).play?.text == "Preview")
    }

    @Test("only a track offers a save, and a save in flight cannot be tapped")
    func saveOnlyOnTracks() {
        #expect(row(Fixture.album("a1")).save == nil)
        #expect(row(Fixture.track("t1")).save?.isEnabled == true)
        #expect(row(Fixture.track("t1"), saveState: .saving).save?.isEnabled == false)
    }

    @Test("a favourite mark shows on, and cannot be tapped while it changes")
    func favouriteMark() {
        let marked = row(Fixture.track("t1"), isOn: true)
        let busy = row(Fixture.track("t1"), isBusy: true)

        #expect(marked.favorite.isOn)
        #expect(marked.favorite.text == "Favourited")
        #expect(!busy.favorite.isEnabled)
        #expect(busy.favorite.isWorking)
    }
}
