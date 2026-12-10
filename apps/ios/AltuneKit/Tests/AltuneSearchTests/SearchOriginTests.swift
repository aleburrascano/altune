import AltuneSearch
import Foundation
import Testing

/// The search a play started from is named in its listen events, as the web app does with the
/// `sid` link parameter.
@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SearchOriginTests {
    let rig = Rig()

    private func played() -> [PlayTrack] {
        guard case .library(let tracks)? = rig.playback.requests.first else { return [] }
        return tracks
    }

    @Test("a play started from search results carries the search id, and so does a row's page")
    func playFromResults() async {
        let model = rig.searchModel()
        let hit = Fixture.track("t1", owned: Fixture.owned(.ready, id: "u1"))
        await rig.search.onSearch { _ in Fixture.page([hit], searchID: "search-7") }
        await model.submit("daft")

        model.rows.play(hit)

        #expect(played().map(\.trackID) == ["u1"])
        #expect(played().map(\.searchID) == ["search-7"])
        #expect(model.rows.row(for: hit, at: 0).detail?.searchID == "search-7")
    }

    @Test("a play with no search behind it has no search id")
    func playWithoutSearch() {
        let hit = Fixture.track("t1", owned: Fixture.owned(.ready, id: "u1"))

        rig.rowActions().play(hit)

        #expect(played().map(\.searchID) == [nil])
    }

    @Test("a page opened from a search plays with that search's id")
    func playOnDetailPage() async throws {
        let album = Fixture.album("a1")
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready, id: "u1"))
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(albumTracks: .success(HitList(items: [ready])))
        let opened = try #require(DetailTarget(hit: album, searchID: "search-3"))
        let model = rig.feature.makeAlbumDetail(opened)
        await model.load()

        model.playAll()

        #expect(played().map(\.searchID) == ["search-3"])
    }

    @Test("a blank search id counts as none")
    func blankSearchID() throws {
        let target = try #require(DetailTarget(hit: Fixture.track("t1"), searchID: ""))

        #expect(target.searchID == nil)
    }
}
