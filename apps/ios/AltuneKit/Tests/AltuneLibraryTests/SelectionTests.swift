import AltuneAuthTesting
import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct SelectionTests {
    let rig = Rig()

    private func deletedIDs(_ log: FakeLibraryContentServer) async -> [String] {
        await log.log.calls.compactMap { call -> String? in
            if case .delete(let id) = call { return id }
            return nil
        }
    }

    @Test("a tap selects, a second tap unselects, and clear empties it")
    func selecting() {
        let selection = rig.feature.makeTrackSelection()
        selection.toggle("a")
        selection.toggle("b")
        selection.toggle("a")
        #expect(selection.selected == ["b"])
        #expect(selection.isSelecting && selection.count == 1)
        selection.select(all: ["a", "b", "c"])
        #expect(selection.count == 3)
        selection.keep(only: ["a"])
        #expect(selection.selected == ["a"])
        selection.clear()
        #expect(!selection.isSelecting)
    }

    @Test("deleting sends one request per track and drops them from the selection")
    func deletes() async {
        let selection = rig.feature.makeTrackSelection()
        let removed = Recorder()
        selection.onDeleted = { removed.set($0) }
        selection.select(all: ["a", "b", "c"])

        await selection.deleteSelected()

        #expect(Set(await deletedIDs(rig.library)) == ["a", "b", "c"])
        #expect(selection.selected.isEmpty)
        #expect(selection.failure == nil)
        #expect(removed.value == ["a", "b", "c"])
    }

    @Test("never more than four requests are in flight, and every track is still deleted")
    func capsConcurrency() async throws {
        let gate = Gate()
        let flight = Concurrency()
        await rig.library.onDelete { _ in
            await flight.enter()
            await gate.pass()
            await flight.leave()
            return .success(())
        }
        let selection = rig.feature.makeTrackSelection()
        let ids = (1...10).map { "t\($0)" }
        selection.select(all: ids)

        let run = Task { await selection.deleteSelected() }
        try await rig.library.log.waitForCalls(4)
        #expect(await rig.library.log.calls.count == 4)
        await gate.open()
        await run.value

        #expect(await flight.highest == 4)
        #expect(Set(await deletedIDs(rig.library)) == Set(ids))
        #expect(selection.selected.isEmpty)
    }

    @Test("a track the server says is gone counts as deleted")
    func alreadyGone() async {
        await rig.library.onDelete { id in
            id == "b" ? .failure(.refused(.notFound)) : .success(())
        }
        let selection = rig.feature.makeTrackSelection()
        selection.select(all: ["a", "b"])

        await selection.deleteSelected()

        #expect(selection.selected.isEmpty)
        #expect(selection.failure == nil)
    }

    @Test("tracks that failed stay selected so the person can try again, with a count and a reason")
    func partialFailure() async {
        await rig.library.onDelete { id in
            id == "b" ? .failure(.refused(.server)) : .success(())
        }
        let selection = rig.feature.makeTrackSelection()
        let removed = Recorder()
        selection.onDeleted = { removed.set($0) }
        selection.select(all: ["a", "b", "c"])

        await selection.deleteSelected()

        #expect(selection.selected == ["b"])
        #expect(
            selection.failure
                == "1 of 3 songs could not be removed. The server had a problem. Try again.")
        #expect(removed.value == ["a", "c"])
        #expect(!selection.isDeleting)
    }

    @Test("clearing the selection clears the failure of the last delete")
    func clearForgetsFailure() async {
        await rig.library.onDelete { _ in .failure(.refused(.server)) }
        let selection = rig.feature.makeTrackSelection()
        selection.select(all: ["a"])
        await selection.deleteSelected()
        #expect(selection.failure != nil)

        selection.clear()

        #expect(selection.failure == nil)
        #expect(selection.selected.isEmpty)
    }

    @Test("a second delete while one runs sends nothing, and the selection is locked")
    func noDoubleSend() async throws {
        let gate = Gate()
        await rig.library.onDelete { _ in
            await gate.pass()
            return .success(())
        }
        let selection = rig.feature.makeTrackSelection()
        selection.select(all: ["a", "b"])

        let run = Task { await selection.deleteSelected() }
        try await rig.library.log.waitForCalls(2)
        try #require(selection.isDeleting)
        await selection.deleteSelected()
        selection.toggle("c")
        selection.clear()
        #expect(selection.selected == ["a", "b"])
        await gate.open()
        await run.value

        #expect(await rig.library.log.calls.count == 2)
    }

    @Test("a run that is stopped sends no more and does not report a failure")
    func stopped() async throws {
        let gate = Gate()
        await rig.library.onDelete { _ in
            await gate.pass()
            return .success(())
        }
        let selection = rig.feature.makeTrackSelection()
        selection.select(all: (1...8).map { "t\($0)" })

        let run = Task { await selection.deleteSelected() }
        try await rig.library.log.waitForCalls(4)
        run.cancel()
        await gate.open()
        await run.value

        #expect(await rig.library.log.calls.count == 4)
        #expect(selection.selected.count == 4)
        #expect(selection.failure == nil)
    }

    @Test("no request starts after a minute, and what was left is reported")
    func deadline() async throws {
        let gate = Gate()
        await rig.library.onDelete { _ in
            await gate.pass()
            return .success(())
        }
        let selection = rig.feature.makeTrackSelection()
        selection.select(all: (1...10).map { "t\($0)" })

        let run = Task { await selection.deleteSelected() }
        try await rig.library.log.waitForCalls(4)
        rig.clock.advance(by: 61)
        await gate.open()
        await run.value

        #expect(await rig.library.log.calls.count == 4)
        #expect(selection.selected.count == 6)
        #expect(
            selection.failure == "6 of 10 songs could not be removed. Try again.")
    }

    @Test("deleting nothing sends nothing")
    func empty() async {
        let selection = rig.feature.makeTrackSelection()
        await selection.deleteSelected()
        #expect(await rig.library.log.calls.isEmpty)
    }

    @Test("deleting from the tracks tab drops the rows without reloading")
    func dropsRows() async throws {
        await rig.library.onTracks { _, _ in .success(Fixture.page(Fixture.tracks(1...3))) }
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let tracks = try #require(model.tracks)
        tracks.stopPolling()
        tracks.selection.select(all: ["t1", "t3"])

        await tracks.selection.deleteSelected()

        #expect(model.tracks?.list.items.map(\.id) == ["t2"])
        let loads = await rig.library.log.calls.filter {
            if case .tracks = $0 { return true }
            return false
        }
        #expect(loads.count == 1)
    }

    @Test("one delete: gone counts as done, and a failure is worded and keeps the row")
    func singleDelete() async {
        let actions = rig.feature.makeTrackActions()
        let removed = Recorder()
        actions.onDeleted = { removed.set([$0]) }

        #expect(await actions.delete(Fixture.track("a")))
        #expect(removed.value == ["a"])

        await rig.library.onDelete { _ in .failure(.refused(.notFound)) }
        #expect(await actions.delete(Fixture.track("b")))
        #expect(actions.failure == nil)

        await rig.library.onDelete { _ in .failure(.offline) }
        #expect(!(await actions.delete(Fixture.track("c"))))
        #expect(
            actions.failure == "Couldn't remove Song c. You seem to be offline. Try again.")
        #expect(removed.value == ["b"])
    }

    @Test("a retry goes through the downloads once, and then the list looks again")
    func retry() async {
        let actions = rig.feature.makeTrackActions()
        let retried = Recorder()
        actions.onRetried = { retried.set([$0]) }

        await actions.retry(Fixture.track("a", status: .failed))

        #expect(await rig.downloads.log.calls == ["a"])
        #expect(await rig.library.log.calls.isEmpty)
        #expect(retried.value == ["a"])
        #expect(actions.failure == nil)
    }

    @Test("a refused retry names the song and says why, and the list looks again")
    func retryRefused() async {
        let actions = rig.feature.makeTrackActions()
        let retried = Recorder()
        actions.onRetried = { retried.set([$0]) }
        await rig.downloads.onRetry { _ in .refused(why: "Downloads are paused.") }

        await actions.retry(Fixture.track("b", status: .failed))

        #expect(actions.failure == "Song b: Downloads are paused.")
        #expect(retried.value == ["b"])
    }

    @Test("each song keeps its own refusal until that song is retried")
    func refusalsStayApart() async {
        let actions = rig.feature.makeTrackActions()
        await rig.downloads.onRetry { .refused(why: "No \($0).") }
        await actions.retry(Fixture.track("a", status: .failed))
        await actions.retry(Fixture.track("b", status: .failed))
        #expect(await actions.delete(Fixture.track("c")))
        #expect(actions.failure == "Song a: No a.\nSong b: No b.")

        await rig.downloads.onRetry { _ in .started }
        await actions.retry(Fixture.track("a", status: .failed))

        #expect(actions.failure == "Song b: No b.")
    }

    @Test("a refusal does not hide the failure of a later delete")
    func refusalBesideAFailure() async {
        let actions = rig.feature.makeTrackActions()
        await rig.downloads.onRetry { _ in .refused(why: "Downloads are paused.") }
        await rig.library.onDelete { _ in .failure(.offline) }

        await actions.retry(Fixture.track("a", status: .failed))
        _ = await actions.delete(Fixture.track("b"))

        #expect(
            actions.failure
                == "Song a: Downloads are paused.\n"
                + "Couldn't remove Song b. You seem to be offline. Try again.")
    }

    @Test("a retry of a song that is no longer in the library takes it off the list")
    func retryGone() async throws {
        await rig.library.onTracks { _, _ in
            .success(Fixture.page([Fixture.track("a", status: .failed)]))
        }
        await rig.downloads.onRetry { _ in .refused(why: "Gone.") }
        let tracks = rig.feature.makeTrackList(scope: .album(identityKey: "i1"))
        await tracks.load()
        await rig.library.onTracks { _, _ in .success(Fixture.page([])) }

        await tracks.actions.retry(Fixture.track("a", status: .failed))

        #expect(tracks.list.items.isEmpty)
        #expect(tracks.actions.failure == "Song a: Gone.")
    }
}

@MainActor
final class Recorder {
    private(set) var value: Set<String> = []

    func set(_ ids: Set<String>) {
        value = ids
    }
}
