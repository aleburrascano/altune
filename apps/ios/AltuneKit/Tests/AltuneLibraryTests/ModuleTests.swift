import AltuneLibrary
import Testing

struct ModuleTests {
    @Test("the module links and names itself")
    func linked() {
        #expect(AltuneLibraryModule.name == "AltuneLibrary")
    }
}
