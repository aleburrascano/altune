import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "The unreleased results say looking, unavailable or empty, or show a preview or all",
    .timeLimit(.minutes(1)))
struct UnreleasedResultsContentTests {
    private let songs = (1...4).map {
        UnreleasedHit(identityKey: IdentityKey("u\($0)"), title: "U\($0)")
    }

    @Test("looking and a failure are worded the same in the preview and the full list")
    func loadingAndFailure() {
        for isPreview in [true, false] {
            #expect(
                UnreleasedResultsContent(.loading, isPreview: isPreview)
                    == .loading(Strings.Search.Unreleased.Looking.status))
            #expect(
                UnreleasedResultsContent(.failed(.offline), isPreview: isPreview)
                    == .failed(Strings.Search.Unreleased.Unavailable.failed))
        }
    }

    @Test("an empty list shows nothing in the preview and says so in the full list")
    func empty() {
        #expect(UnreleasedResultsContent(.loaded([]), isPreview: true) == .nothing)
        #expect(
            UnreleasedResultsContent(.loaded([]), isPreview: false)
                == .empty(Strings.Search.Unreleased.empty))
    }

    @Test("the preview shows the first three and says there are more, the full list shows all")
    func previewAndAll() {
        #expect(
            UnreleasedResultsContent(.loaded(songs), isPreview: true)
                == .preview(Array(songs.prefix(3)), hasMore: true))
        #expect(UnreleasedResultsContent(.loaded(songs), isPreview: false) == .rows(songs))
    }
}
