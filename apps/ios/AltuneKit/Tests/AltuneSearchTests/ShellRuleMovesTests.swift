import AltuneSearch
import AltuneShared
import AltuneStrings
import Foundation
import Testing

@Suite("The rules Shell asks Core for: text, follow, suggestions, playback, favourites")
struct ShellRuleMovesTests {
    @Test(
        "a read replaced by other text fails as cancelled, an overtaken one gives the newest outcome"
    )
    func replacedReads() {
        var tickets = ReadTickets()
        let ticket = tickets.issue(for: "a")

        #expect(tickets.isReplaced(ticket, query: "b"))
        #expect(!tickets.isReplaced(ticket, query: "a"))
        #expect(tickets.failure(of: ticket, query: "b", newest: nil) == .cancelled)
        #expect(tickets.failure(of: ticket, query: "a", newest: .offline) == .offline)
    }

    @Test("a list's text is other than the asked text only when it differs")
    func otherText() {
        #expect(UnreleasedQuery.isOther(nil, than: ""))
        #expect(UnreleasedQuery.isOther("a", than: "b"))
        #expect(!UnreleasedQuery.isOther("a", than: "a"))
    }

    @Test("only a pending list within its budget is still being found")
    func finding() {
        #expect(PendingFollow.finding.isFinding)
        #expect(!PendingFollow.done.isFinding)
        #expect(!PendingFollow.budgetSpent.isFinding)
    }

    @Test("suggestions show for typed text that is not the committed search")
    func suggestions() {
        let found = [Suggestion(text: "daft punk", kind: .artist)]

        #expect(SearchQuery.suggestions(found, typed: "daf", committed: "") == found)
        #expect(SearchQuery.suggestions(found, typed: "daf", committed: "daf").isEmpty)
        #expect(SearchQuery.suggestions(found, typed: "d", committed: "").isEmpty)
    }

    @Test("a top match found after its task was cancelled is cancelled")
    func topMatchCancelled() {
        let page = Fixture.page([Fixture.artist("r1")])

        #expect(TopMatchOutcome(page: page, name: "r1", isCancelled: true) == .cancelled)
        #expect(TopMatchOutcome(page: page, name: "r1") != .cancelled)
    }

    @Test("a ready track plays from the library, else its preview, else nothing")
    func playback() throws {
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        let preview = Fixture.track("t2", preview: true)
        let track = try #require(ready.playableTrack)

        #expect(
            PlayRequest.hit(ready, from: "s1")
                == .library(tracks: [track.found(in: "s1")]))
        #expect(
            PlayRequest.hit(preview, from: nil)
                == .preview(url: try #require(preview.previewURL), title: preview.title))
        #expect(PlayRequest.hit(Fixture.track("t3"), from: nil) == nil)
        #expect(PlayRequest.tracks([], from: nil) == nil)
    }

    @Test("a failed favourite says whether it was an add or a remove, and full favourites say so")
    func favourites() {
        let hit = Fixture.track("t1")
        let reason = RequestFailure.offline.reason

        #expect(
            hit.favoriteFailure(.offline, adding: true)
                == Strings.Search.Favorite.Item.failed(title: hit.title, reason: reason))
        #expect(
            hit.favoriteFailure(.offline, adding: false)
                == Strings.Search.Favorite.Remove.failed(title: hit.title, reason: reason))
        #expect(hit.favoriteFailure(.cancelled, adding: true) == nil)
        #expect(FavoriteAddOutcome.full.isFull)
        #expect(FavoriteAddOutcome.full.message == Strings.Search.Favorite.Full.failed)
        #expect(FavoriteAddOutcome.added.message == nil)
    }

    @Test("only a cancelled request is cancelled")
    func cancelled() {
        #expect(RequestFailure.cancelled.isCancelled)
        #expect(!RequestFailure.offline.isCancelled)
    }

    @Test("a download is looked at until its budget of looks is spent")
    func acquisitionBudget() {
        #expect(AcquisitionBudget.allows(looks: 0))
        #expect(AcquisitionBudget.allows(looks: AcquisitionBudget.maximumLooks - 1))
        #expect(!AcquisitionBudget.allows(looks: AcquisitionBudget.maximumLooks))
    }

    @Test("an older read of the same text waits for the newest, and a read of other text does not")
    func waitsForNewest() {
        var tickets = ReadTickets()
        let older = tickets.issue(for: "a")
        let newest = tickets.issue(for: "a")

        #expect(tickets.waitsForNewest(older, query: "a"))
        #expect(!tickets.waitsForNewest(newest, query: "a"))
        #expect(!tickets.waitsForNewest(older, query: "b"))
    }

    @Test("a failed read shows why, and a cancelled one keeps what was shown")
    func failureShownAfter() {
        let failed = Strings.Search.Unreleased.List.failed(reason:)

        #expect(
            FailureMessage.shown(after: .offline, shown: "before", failed)
                == failed(RequestFailure.offline.reason))
        #expect(FailureMessage.shown(after: .cancelled, shown: "before", failed) == "before")
        #expect(FailureMessage.shown(after: .cancelled, shown: nil, failed) == nil)
    }
}
