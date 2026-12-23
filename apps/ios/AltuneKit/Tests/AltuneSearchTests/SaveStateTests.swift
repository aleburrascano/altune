import AltuneSearch
import Foundation
import Testing

@Suite(
    "A save state names its button and says where the track stands",
    .timeLimit(.minutes(1)))
struct SaveStateTests {
    @Test(
        "each save state names its button and says whether pressing it saves",
        arguments: [
            (SaveState.add, "Save", true),
            (.saving, "Saving…", false),
            (.ready, "Saved", false),
            (.failed, "Retry", true),
            (.unknown, "In library", false),
        ]
    )
    func saveStateButton(state: SaveState, text: String, actionable: Bool) {
        #expect(state.text == text)
        #expect(state.isActionable == actionable)
    }

    @Test(
        "each save state explains where the track stands",
        arguments: [
            (SaveState.add, "Not in your library yet. Save it to download it."),
            (.saving, "Downloading to your library…"),
            (.ready, "In your library."),
            (.unknown, "In your library."),
            (.failed, "The download failed. Press Retry to try again."),
        ]
    )
    func saveStateExplanation(state: SaveState, text: String) {
        #expect(state.explanation == text)
    }
}
