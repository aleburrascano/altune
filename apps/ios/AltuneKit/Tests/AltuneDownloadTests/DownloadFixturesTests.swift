import AltuneDownload
import AltuneDownloadTesting
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct DownloadFixturesTests {
    private func heading(_ scene: DownloadFixtures.Scene) -> String? {
        BarDisplay(DownloadFixtures.service(scene: scene).store.state.items)?.heading
    }

    @Test(
        "each scene reaches the bar state it is named for",
        arguments: [
            (DownloadFixtures.Scene.idle, nil),
            (.finding, "Downloading \"Midnight City\""),
            (.downloading, "Downloading \"Midnight City\""),
            (.finishing, "Downloading \"Midnight City\""),
            (.done, "Done"),
            (.failed, "1 failed"),
            (.threeFailed, "3 failed"),
            (.mixed, "Downloading 2 songs, 1 failed"),
            (.retryRefused, "Downloading 2 songs, 1 failed"),
            (.songGone, "Downloading 2 songs, 1 failed"),
        ])
    func scenes(scene: DownloadFixtures.Scene, expected: String?) {
        #expect(heading(scene) == expected)
    }

    @Test("a refused retry shows its words, and Retry again only while the song is in the library")
    func refused() {
        let refused = DownloadFixtures.service(scene: .retryRefused).store.shown("lights")
        let gone = DownloadFixtures.service(scene: .songGone).store.shown("lights")

        #expect(refused?.refusalText == RetryRefusal.coolingDown.text)
        #expect(refused?.retry == .offered)
        #expect(gone?.refusalText == RetryRefusal.notFound.text)
        #expect(gone?.retry == RetryState.none)
    }
}
