import AltuneOffline
import Testing

struct ModuleTests {
    @Test("the module links and names itself")
    func linked() {
        #expect(AltuneOfflineModule.name == "AltuneOffline")
    }
}
