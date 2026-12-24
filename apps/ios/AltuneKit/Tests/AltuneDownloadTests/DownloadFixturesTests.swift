import AltuneDownload
import AltuneDownloadTesting
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct DownloadFixturesTests {
    private func heading(_ scene: DownloadFixtures.Scene) -> String? {
        DownloadFixtures.service(scene: scene).state.bar?.heading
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
            (.replaceFailed, "1 failed"),
            (.interrupted, "Downloading \"Midnight City\""),
            (.mixed, "Downloading 2 songs, 1 failed"),
            (.more, "Downloading 2+ songs, 1 failed"),
            (.retryWaits, "Downloading 2 songs, 1 failed"),
            (.retryRefused, "Downloading 2 songs, 1 failed"),
            (.trackGone, "Downloading 2 songs, 1 failed"),
        ])
    func scenes(scene: DownloadFixtures.Scene, expected: String?) {
        #expect(heading(scene) == expected)
    }
}
