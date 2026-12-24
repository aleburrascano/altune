import AltuneSearch
import AltuneShared
import Testing

@Suite(
    "Recent searches are cleared one clear at a time, and come back when it fails",
    .timeLimit(.minutes(1)))
struct HistoryTests {
    @Test("clear starts only when not clearing and a list is shown")
    func clearStart() {
        let entry = HistoryEntry(query: "daft")
        #expect(Load.loaded([entry]).clearable(isClearing: false) == [entry])
        #expect(Load.loaded([entry]).clearable(isClearing: true) == nil)
        #expect(Load<[HistoryEntry]>.loading.clearable(isClearing: false) == nil)
    }

    @Test("clear shows an empty list first and puts the old one back when it fails")
    func historyClearing() {
        let entry = HistoryEntry(query: "daft")
        let clearing = HistoryClearing(before: [entry])
        #expect(clearing.shownFirst == .loaded([]))
        #expect(clearing.shownOnFailure == .loaded([entry]))
    }
}

@Suite("A suggestion is labelled by its kind", .timeLimit(.minutes(1)))
struct SuggestionKindTests {
    @Test(
        "artists, tracks and albums are named, and queries and others say search",
        arguments: [
            (SuggestionKind.artist, "Artist"), (.track, "Song"), (.album, "Album"),
            (.query, "Search"), (.other, "Search"),
        ])
    func label(kind: SuggestionKind, label: String) {
        #expect(kind.label == label)
    }
}
