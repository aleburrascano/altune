import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
private final class Seen {
    struct Delete {
        let items: Int
        var done: Int
        var failed: Int
    }

    var changes: [(PlaylistChangeKind, Bool?)] = []
    var deletes: [Delete] = []
    var pagesStarted = 0
    var pagesFinished = 0

    var signals: LibrarySignals {
        LibrarySignals(
            playlistChange: { [self] kind in
                changes.append((kind, nil))
                let index = changes.count - 1
                return { [self] succeeded in changes[index].1 = succeeded }
            },
            selectionDelete: { [self] items in
                deletes.append(Delete(items: items, done: -1, failed: -1))
                let index = deletes.count - 1
                return { [self] done, failed in
                    deletes[index] = Delete(items: items, done: done, failed: failed)
                }
            },
            listEndNear: { [self] in
                pagesStarted += 1
                return { [self] in pagesFinished += 1 }
            })
    }
}

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct LibrarySignalsTests {
    let rig = Rig()
    private let seen = Seen()

    private var feature: LibraryFeature {
        LibraryFeature(
            servers: LibraryServers(
                library: rig.library, playlists: rig.playlists, maintenance: rig.maintenance),
            downloads: rig.downloads, clock: rig.clock, newKey: { "key" }, signals: seen.signals)
    }

    @Test("[playlists.create] [playlists.delete] a change starts, then ends with its result")
    func playlistChanges() async {
        let model = feature.makePlaylistsModel()
        let mix = Fixture.playlist("p")
        await rig.playlists.onCreate { _, _ in .success(mix) }
        await rig.playlists.onDelete { _ in .failure(.offline) }

        _ = await model.create(name: "Road")
        _ = await model.delete(mix)

        #expect(seen.changes.map(\.0) == [.create, .delete])
        #expect(seen.changes.map(\.1) == [true, false])
    }

    @Test("[library-browse.filter.select] paging the tracks tells the port each page")
    func nextPage() async throws {
        await rig.library.onTracks { _, request in
            request.offset == 0
                ? .success(Fixture.page(Fixture.tracks(1...2), total: 3, hasMore: true))
                : .success(Fixture.page(Fixture.tracks(3...3), offset: 2, total: 3))
        }
        let model = feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let list = try #require(model.tracks?.list)

        await list.loadMore()
        await list.loadMore()

        #expect(seen.pagesStarted == 1)
        #expect(seen.pagesFinished == 1)
    }

    @Test("loading every page for a bulk action reports no scroll")
    func loadAllIsNotAScroll() async throws {
        await rig.library.onTracks { _, request in
            request.offset == 0
                ? .success(Fixture.page(Fixture.tracks(1...2), total: 3, hasMore: true))
                : .success(Fixture.page(Fixture.tracks(3...3), offset: 2, total: 3))
        }
        let model = feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let list = try #require(model.tracks?.list)

        _ = await list.loadAll()

        #expect(list.items.count == 3)
        #expect(seen.pagesStarted == 0)
    }

    @Test("[library-selection.delete.confirm] a bulk delete reports what went and what stayed")
    func selectionDelete() async {
        await rig.library.onDelete { id in id == "b" ? .failure(.offline) : .success(()) }
        let selection = feature.makeTrackSelection()
        selection.select(all: ["a", "b", "c"])

        await selection.deleteSelected()

        #expect(seen.deletes.count == 1)
        #expect(seen.deletes.first?.items == 3)
        #expect(seen.deletes.first?.done == 2)
        #expect(seen.deletes.first?.failed == 1)
    }

    @Test("a change refused because another is running starts nothing")
    func busyStartsNothing() async {
        let gate = Gate()
        await rig.playlists.onDelete { _ in
            await gate.pass()
            return .success(())
        }
        let model = feature.makePlaylistsModel()
        let first = Task { await model.delete(Fixture.playlist("p")) }
        while !model.isBusy { await Task.yield() }

        let second = await model.delete(Fixture.playlist("q"))
        await gate.open()
        _ = await first.value

        guard case .busy = second else {
            Issue.record("expected busy, got \(second)")
            return
        }
        #expect(seen.changes.count == 1)
    }
}
