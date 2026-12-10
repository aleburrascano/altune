import AltuneSearch
import Testing

struct ModuleTests {
    @Test("the module links and names itself")
    func linked() {
        #expect(AltuneSearchModule.name == "AltuneSearch")
    }
}
