import AltuneAPI
import AltuneDownload
import Testing

@Suite(.timeLimit(.minutes(1)))
struct PhaseTests {
    @Test(
        "every stage of the server's contract shows as a step",
        arguments: Components.Schemas.AcquisitionStage.allCases)
    func stage(_ stage: Components.Schemas.AcquisitionStage) {
        #expect(InFlightPhase(stage: stage.rawValue) != nil)
    }
}
