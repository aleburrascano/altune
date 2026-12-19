import AltuneSearch
import AltuneSearchTesting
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

    @Test("only a cancelled request is cancelled, and every other failure is reported")
    func cancelled() {
        #expect(RequestFailure.cancelled.isCancelled)
        #expect(!RequestFailure.offline.isCancelled)
        #expect(RequestFailure.offline.isReported)
        #expect(!RequestFailure.cancelled.isReported)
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

    @Test("save all starts only when nothing is saving and there is a track to save")
    func saveAllStarts() {
        let batch = [NewTrack(hit: Fixture.track("t1"))]

        #expect(SaveAll.starts(isSaving: false, batch: batch))
        #expect(!SaveAll.starts(isSaving: true, batch: batch))
        #expect(!SaveAll.starts(isSaving: false, batch: []))
    }

    @Test("a download look starts once, and goes on while it is wanted and has budget")
    func acquisitionLooks() {
        #expect(AcquisitionBudget.starts(isPolling: false, isAcquiring: true))
        #expect(!AcquisitionBudget.starts(isPolling: true, isAcquiring: true))
        #expect(!AcquisitionBudget.starts(isPolling: false, isAcquiring: false))
        #expect(AcquisitionBudget.continues(isCancelled: false, isAcquiring: true, looks: 0))
        #expect(!AcquisitionBudget.continues(isCancelled: true, isAcquiring: true, looks: 0))
        #expect(!AcquisitionBudget.continues(isCancelled: false, isAcquiring: false, looks: 0))
        #expect(
            !AcquisitionBudget.continues(
                isCancelled: false, isAcquiring: true, looks: AcquisitionBudget.maximumLooks))
    }

    @Test("suggestions show only for the newest read of the typed text, unless cancelled")
    func suggestionsShown() {
        var tickets = ReadTickets()
        let older = tickets.issue(for: "a")
        let newest = tickets.issue(for: "a")

        #expect(tickets.shows(newest, query: "a", isCancelled: false))
        #expect(!tickets.shows(newest, query: "a", isCancelled: true))
        #expect(!tickets.shows(older, query: "a", isCancelled: false))
        #expect(!tickets.shows(newest, query: "b", isCancelled: false))
    }

    @Test("the unreleased list reads again only for new text, and commits only with an artist")
    func unreleasedReadsAndCommits() {
        #expect(UnreleasedQuery.needsRead(isReading: false, shown: "a", query: "b"))
        #expect(!UnreleasedQuery.needsRead(isReading: true, shown: "a", query: "b"))
        #expect(!UnreleasedQuery.needsRead(isReading: false, shown: "b", query: "b"))
        #expect(UnreleasedQuery.commits("b", over: "a", hasArtist: true))
        #expect(!UnreleasedQuery.commits("b", over: "a", hasArtist: false))
        #expect(!UnreleasedQuery.commits("a", over: "a", hasArtist: true))
    }

    @Test("load more reads only when no page is loading and there is a next page")
    func loadMoreReads() {
        let more = [Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")]
        let last = [Fixture.page([Fixture.track("t1")], hasMore: false, searchID: "s-1")]

        #expect(MorePages.idle.canLoad(after: more))
        #expect(!MorePages.loading.canLoad(after: more))
        #expect(!MorePages.idle.canLoad(after: last))
    }

    @Test("save all counts as failed every asked track that was not added, and keeps album order")
    func saveAllCounts() {
        let album = Fixture.album("a1")
        let unsaved = [Fixture.track("t1"), Fixture.track("t2"), Fixture.track("t3")]

        #expect(SaveAllOutcome(asked: 3, added: 2) == SaveAllOutcome(saved: 2, failed: 1))
        #expect(SaveAll.added([2, 0], of: unsaved) == [unsaved[0], unsaved[2]])
        #expect(SaveAll.batch(unsaved, from: album).count == 3)
    }

    @Test("a look reads again only the pages it wants, in page order")
    func pagePositions() {
        let pages = [
            Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1"),
            Fixture.page(
                [Fixture.track("t2", owned: Fixture.owned(.pending))], offset: 1, searchID: "s-1"),
        ]

        #expect(pages.positions(where: \.isAcquiring) == [1])
        #expect(pages.positions(where: { _ in true }) == [0, 1])
    }

    @Test("a favourites list that failed says why, and a cancelled one says nothing")
    func favouritesLoadMessage() {
        #expect(
            FailureMessage.favoritesLoad(.offline)
                == Strings.Favorites.Load.failed(reason: RequestFailure.offline.reason))
        #expect(FailureMessage.favoritesLoad(.cancelled) == nil)
        #expect(FailureMessage.favoritesLoad(nil) == nil)
        #expect(FailureMessage.favoritesLoad(after: .cancelled, shown: "shown") == "shown")
        #expect(FailureMessage.favoritesLoad(after: nil, shown: "shown") == nil)
        #expect(
            FailureMessage.favoritesLoad(after: .offline, shown: "shown")
                == FailureMessage.favoritesLoad(.offline))
    }

    @Test("found suggestions are announced, and none are not")
    func suggestionsAnnounced() {
        #expect(SearchQuery.announces([Suggestion(text: "daft punk", kind: .artist)]))
        #expect(!SearchQuery.announces([]))
    }

    @Test(
        "a state that left the line before its turn goes back to what it was, unless another read changed it"
    )
    func loadMoreAfterSkip() {
        #expect(ReadEnded.skipped.shown(MorePages.loading, before: .idle) == .idle)
        #expect(ReadEnded.skipped.shown(MorePages.loading, before: .failed("x")) == .failed("x"))
        #expect(ReadEnded.read.shown(MorePages.idle, before: .failed("x")) == .idle)
        #expect(ReadEnded.skipped.shown(MorePages.idle, before: .failed("x")) == .idle)
        #expect(ReadEnded.skipped.shown(ResolutionPhase.loading, before: .missing) == .missing)
        #expect(ReadEnded.skipped.shown(Load<Int>.loading, before: .loaded(1)) == .loaded(1))
        #expect(ReadEnded.skipped.shown(Load<Int>.loaded(2), before: .loaded(1)) == .loaded(2))
        #expect(ReadEnded.read.shown(Load<Int>.loading, before: .loaded(1)) == .loading)
    }

    @Test(
        "a favourites list keeps the shown keys, adds the landed adds it did not list, and counts both"
    )
    func favouritesKept() {
        let first = FakeFavoritesServer.entry(
            FavoriteRef(
                kind: .other, title: "A", subtitle: nil, imageURL: nil, source: nil, section: .track
            ))
        let second = FakeFavoritesServer.entry(
            FavoriteRef(
                kind: .other, title: "B", subtitle: nil, imageURL: nil, source: nil, section: .track
            ))
        let list = FavoriteList(entries: [first, second], total: 5)

        let none = FavoriteAdds()
        #expect(
            list.shown(keys: [second.key], adds: none) == FavoriteList(entries: [second], total: 4))
        #expect(list.shown(keys: nil, adds: none) == list)
        let third = FakeFavoritesServer.entry(
            FavoriteRef(
                kind: .other, title: "C", subtitle: nil, imageURL: nil, source: nil, section: .track
            ))
        let landed = none.after(.added, adding: third)
        #expect(
            list.shown(keys: [second.key, third.key], adds: landed)
                == FavoriteList(entries: [third, second], total: 5))
        #expect(
            list.shown(keys: [second.key], adds: landed)
                == FavoriteList(entries: [second], total: 4))
        #expect(none.after(.full, adding: third) == none)
        #expect(landed.dropping([third.key]) == none)
        #expect(
            list.shown(keys: [first.key], adds: none.after(.added, adding: first))
                == FavoriteList(entries: [first], total: 4))
    }

    @Test("a favourite's message after an add or a remove")
    func favouriteMessages() {
        let hit = Fixture.track("t1")
        let reason = RequestFailure.offline.reason

        #expect(hit.favoriteMessage(added: .success(.added)) == nil)
        #expect(hit.favoriteMessage(added: .success(.full)) == Strings.Search.Favorite.Full.failed)
        #expect(
            hit.favoriteMessage(added: .failure(.offline))
                == Strings.Search.Favorite.Item.failed(title: hit.title, reason: reason))
        #expect(hit.favoriteMessage(removed: nil) == nil)
        #expect(
            hit.favoriteMessage(removed: .offline)
                == Strings.Search.Favorite.Remove.failed(title: hit.title, reason: reason))
        #expect(FailureMessage.favoriteRemove(.cancelled) == nil)
        #expect(
            FailureMessage.favoriteRemove(.offline)
                == Strings.Favorites.Remove.failed(reason: reason))
    }

    @Test("a next page goes after the pages already loaded")
    func pageAdded() {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let second = Fixture.page([Fixture.track("t2")], offset: 1, searchID: "s-1")

        #expect([first].adding(second) == [first, second])
    }
}
