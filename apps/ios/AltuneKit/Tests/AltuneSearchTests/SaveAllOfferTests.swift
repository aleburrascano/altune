import AltuneSearch
import Testing

@Suite("Save all offers the unsaved tracks not already being saved")
struct SaveAllOfferTests {
    @Test("a saved track and one being saved are not offered")
    func offered() {
        let saving = Fixture.track("t2")
        let tracks = [
            Fixture.track("t1"), saving, Fixture.track("t3", owned: Fixture.owned(.pending)),
        ]

        let offered = SaveAll.offered(tracks) { $0 == saving }

        #expect(offered == [Fixture.track("t1")])
    }
}
