import AltuneTelemetry
import Testing

struct ModuleTests {
    @Test("the module links and names itself")
    func linked() {
        #expect(AltuneTelemetryModule.name == "AltuneTelemetry")
    }
}
