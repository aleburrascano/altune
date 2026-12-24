import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "The library section says it is loading, failed or empty, or counts its tracks",
    .timeLimit(.minutes(1)))
struct LibraryTracksViewTests {
    @Test("a loading section says the library is loading, and a failed one says why it failed")
    func loadingAndFailure() {
        #expect(
            LibraryTracksView(.loading, more: .idle) == .loading(Strings.Library.Loading.status))
        #expect(
            LibraryTracksView(.failed(.offline), more: .idle)
                == .failed("Couldn't load. You seem to be offline. Try again."))
    }

    @Test("an empty page says so, and a page with tracks counts the whole library")
    func emptyAndCount() {
        let track = LibraryTrack(id: "u1", title: "Song") {
            $0.artist = "Daft Punk"
            $0.album = "Discovery"
            $0.durationSeconds = 65
            $0.status = .failed
        }

        #expect(
            LibraryTracksView(.loaded(LibraryTrackPage(items: [], total: 0)), more: .idle)
                == .empty(Strings.Search.Library.empty))
        #expect(
            LibraryTracksView(.loaded(LibraryTrackPage(items: [track], total: 9)), more: .idle)
                == .rows(
                    count: Strings.Search.Library.count(count: 9), [LibraryRowValue(track)],
                    end: .nothing))
    }
}
