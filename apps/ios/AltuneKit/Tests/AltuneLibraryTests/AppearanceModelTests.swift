import AltuneLibrary
import AltuneLibraryTesting
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct AppearanceModelTests {
    @Test("with nothing saved the app follows the phone")
    func startsWithTheSystem() {
        let model = AppearanceModel(store: MemoryAppearanceStore())
        #expect(model.preference == .system)
    }

    @Test("a saved choice is the choice, and one that is not recognised is the phone's setting")
    func readsWhatWasSaved() {
        #expect(AppearanceModel(store: MemoryAppearanceStore("dark")).preference == .dark)
        #expect(AppearanceModel(store: MemoryAppearanceStore("light")).preference == .light)
        #expect(AppearanceModel(store: MemoryAppearanceStore("sepia")).preference == .system)
        #expect(AppearanceModel(store: MemoryAppearanceStore("")).preference == .system)
    }

    @Test("a choice is kept for the next launch")
    func keepsTheChoice() {
        let store = MemoryAppearanceStore()
        let model = AppearanceModel(store: store)

        model.select(.dark)

        #expect(model.preference == .dark)
        #expect(store.read() == "dark")
        #expect(AppearanceModel(store: store).preference == .dark)
    }

    @Test("the three choices are listed in the order Settings shows them")
    func listsTheChoices() {
        #expect(AppearancePreference.allCases.map(\.title) == ["System", "Light", "Dark"])
    }
}
