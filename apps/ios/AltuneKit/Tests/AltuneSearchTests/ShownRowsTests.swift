import AltuneSearch
import AltuneShared
import Testing

@Suite("A page holds every row it shows, sections included", .timeLimit(.minutes(1)))
struct ShownRowsTests {
    private let saved = Fixture.track("t2", owned: Fixture.owned(.pending))

    private func page(section row: Hit) -> SearchPage {
        Fixture.page([Fixture.track("t1")]) {
            $0.sections = [HitSection(kind: .track, hasMore: false, items: [row])]
        }
    }

    @Test("a row shown only in a section is on the page")
    func showsSectionRow() {
        #expect(page(section: saved).shows(saved.saveKey))
        #expect(!page(section: saved).shows(Fixture.track("t9").saveKey))
    }

    @Test("a page is acquiring when a section row is")
    func acquiringInSection() {
        #expect(page(section: saved).isAcquiring)
        #expect([page(section: Fixture.track("t3")), page(section: saved)].anyAcquiring)
        #expect(![page(section: Fixture.track("t3"))].anyAcquiring)
    }
}
