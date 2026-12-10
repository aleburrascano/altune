import AltuneDownload
import Testing

struct ModuleTests {
    @Test("the module links and names itself")
    func linked() {
        #expect(AltuneDownloadModule.name == "AltuneDownload")
    }
}
