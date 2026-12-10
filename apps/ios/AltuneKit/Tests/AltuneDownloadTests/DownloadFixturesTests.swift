import AltuneDownload
import AltuneDownloadTesting
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct DownloadFixturesTests {
    private func bar(_ scene: DownloadFixtures.Scene) -> BarDisplay {
        BarDisplay(DownloadFixtures.service(scene: scene).store.state.lifecycle.items)
    }

    @Test("each scene reaches the bar state it is named for")
    func scenes() {
        #expect(bar(.finding).phase == .finding)
        #expect(bar(.downloading).heading == "Downloading \"Midnight City\"")
        #expect(bar(.finishing).phase == .finishing)
        #expect(bar(.done).heading == "Done")
        #expect(bar(.failed).heading == "1 failed")
        #expect(bar(.mixed).heading == "Downloading 2 tracks, 1 failed")
    }

    @Test("a fixture retry gives the scripted refusal and leaves the entry failed")
    func retryRefused() async {
        let service = DownloadFixtures.service(scene: .failed)
        let outcome = await service.retry(trackID: "city")
        #expect(outcome == .refused(.coolingDown))
        #expect(service.store.state.lifecycle.entries["city"]?.phase == .failed)
    }

    @Test("a started retry puts the track back to finding")
    func retryStarted() async {
        let service = DownloadFixtures.service(scene: .failed, retry: .started)
        let outcome = await service.retry(trackID: "city")
        #expect(outcome == .started)
        #expect(service.store.state.lifecycle.entries["city"]?.phase == .finding)
    }
}
