import AltuneAuthTesting
import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct PlaybackAndPollingTests {
    let rig = Rig()

    private func feature(_ player: RecordingLibraryPlayback) -> LibraryFeature {
        LibraryFeature(
            servers: LibraryServers(
                library: rig.library, playlists: rig.playlists, maintenance: rig.maintenance),
            downloads: rig.downloads,
            clock: rig.clock,
            newKey: { UUID().uuidString },
            playback: player
        )
    }

    @Test("after a retry on the Library tracks, the list looks again until the track is ready")
    func libraryPollsAfterRetry() async throws {
        let counter = Counter()
        await rig.library.onTracks { _, _ in
            let call = await counter.next()
            let status: AcquisitionStatus = call == 1 ? .failed : call == 2 ? .pending : .ready
            return .success(Fixture.page([Fixture.track("t1", status: status)]))
        }
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let tracks = try #require(model.tracks)
        #expect(rig.clock.pendingDeadlines.isEmpty)

        await tracks.actions.retry(Fixture.track("t1", status: .failed))
        try await rig.clock.waitForSleepers(1)
        #expect(tracks.list.items == [Fixture.track("t1", status: .pending)])

        rig.clock.advance(by: 5)
        await tracks.waitForPollingToEnd()

        #expect(tracks.list.items == [Fixture.track("t1", status: .ready)])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("after a retry on an album's tracks, the list looks again too")
    func groupPollsAfterRetry() async throws {
        let counter = Counter()
        await rig.library.onTracks { _, _ in
            let call = await counter.next()
            let status: AcquisitionStatus = call == 1 ? .failed : call == 2 ? .pending : .ready
            return .success(Fixture.page([Fixture.track("t1", status: status)]))
        }
        let group = rig.feature.makeTrackList(scope: .album(identityKey: "i1"))
        await group.load()

        await group.actions.retry(Fixture.track("t1", status: .failed))
        try await rig.clock.waitForSleepers(1)
        group.stopPolling()

        #expect(group.list.items == [Fixture.track("t1", status: .pending)])
    }

    @Test("a featuring page looks again while a track downloads, and after a retry")
    func featuringPolls() async throws {
        let counter = Counter()
        await rig.library.onFeaturing { _ in
            let call = await counter.next()
            let status: AcquisitionStatus = call == 1 ? .failed : call == 2 ? .pending : .ready
            let items = [Fixture.track("t1", status: status)]
            return .success(FeaturingList(items: items, total: 1))
        }
        let model = rig.feature.makeFeaturing(FeaturedArtist(name: "Ann"))
        await model.load()
        #expect(rig.clock.pendingDeadlines.isEmpty)

        await model.actions.retry(Fixture.track("t1", status: .failed))
        try await rig.clock.waitForSleepers(1)
        #expect(model.tracks.map(\.status) == [.pending])

        rig.clock.advance(by: 5)
        await model.waitForPollingToEnd()

        #expect(model.tracks.map(\.status) == [.ready])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("leaving the featuring page stops the looking")
    func featuringStops() async throws {
        await rig.library.onFeaturing { _ in
            .success(FeaturingList(items: [Fixture.track("t1", status: .pending)], total: 1))
        }
        let model = rig.feature.makeFeaturing(FeaturedArtist(name: "Ann"))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        model.stopPolling()

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a playlist page looks again while a track downloads, and after a retry")
    func playlistPollsAfterRetry() async throws {
        let counter = Counter()
        await rig.playlists.onDetail { _ in
            let call = await counter.next()
            let status: AcquisitionStatus = call == 1 ? .failed : call == 2 ? .pending : .ready
            return .success(
                PlaylistDetail(
                    playlist: Fixture.playlist("p"),
                    totalDurationSeconds: 60,
                    tracks: [Fixture.track("t1", status: status)]))
        }
        let model = rig.feature.makePlaylistDetail(
            id: "p", playlists: rig.feature.makePlaylistsModel())
        await model.load()
        #expect(rig.clock.pendingDeadlines.isEmpty)

        await model.actions.retry(Fixture.track("t1", status: .failed))
        try await rig.clock.waitForSleepers(1)
        #expect(model.tracks.map(\.status) == [.pending])

        rig.clock.advance(by: 5)
        await model.waitForPollingToEnd()

        #expect(model.tracks.map(\.status) == [.ready])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a read that was cancelled does not start the looking again")
    func cancelledReadDoesNotPoll() async {
        await rig.library.onFeaturing { _ in
            .success(FeaturingList(items: [Fixture.track("t1", status: .pending)], total: 1))
        }
        let model = rig.feature.makeFeaturing(FeaturedArtist(name: "Ann"))
        await model.load()
        model.stopPolling()
        #expect(rig.clock.pendingDeadlines.isEmpty)

        let cancelled = Task { @MainActor in
            while !Task.isCancelled { await Task.yield() }
            model.startPolling()
        }
        cancelled.cancel()
        await cancelled.value
        for _ in 0..<50 { await Task.yield() }

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("coming back to a featuring page looks again at a track still downloading")
    func featuringResumesOnReturn() async throws {
        await rig.library.onFeaturing { _ in
            .success(FeaturingList(items: [Fixture.track("t1", status: .pending)], total: 1))
        }
        let model = rig.feature.makeFeaturing(FeaturedArtist(name: "Ann"))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        model.stopPolling()
        #expect(rig.clock.pendingDeadlines.isEmpty)

        await model.loadIfNeeded()
        try await rig.clock.waitForSleepers(1)
        model.stopPolling()

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("play, shuffle and queue pass only the tracks that are ready")
    func readyOnly() {
        let player = RecordingLibraryPlayback()
        let actions = feature(player).makePlaybackActions()
        let tracks = [
            Fixture.track("a"), Fixture.track("b", status: .pending),
            Fixture.track("c", status: .failed), Fixture.track("d"),
        ]

        actions.play(tracks[0], in: tracks)
        actions.playAll(tracks)
        actions.shuffle(tracks)
        actions.addToQueue(tracks)
        actions.play(tracks[1], in: tracks)

        #expect(
            player.calls == [
                .play("a", among: ["a", "d"]), .playAll(["a", "d"]), .shuffle(["a", "d"]),
                .addToQueue(["a", "d"]),
            ])
        #expect(actions.notice == PlaybackActions.nothingReady)
    }

    @Test("with no player yet, the notice says it is coming")
    func noPlayer() {
        let actions = rig.feature.makePlaybackActions()
        actions.playAll([Fixture.track("a")])
        #expect(actions.notice == NoLibraryPlayback.notice)
        actions.dismissNotice()
        #expect(actions.notice == nil)
    }

    @Test("play all reads every page first, so all is all")
    func playAllLoadsEverything() async throws {
        await rig.library.onTracks { _, request in
            switch request.offset {
            case 0:
                return .success(Fixture.page(Fixture.tracks(1...2), total: 5, hasMore: true))
            case 2:
                return .success(
                    Fixture.page(Fixture.tracks(3...4), offset: 2, total: 5, hasMore: true))
            default:
                return .success(Fixture.page(Fixture.tracks(5...5), offset: 4, total: 5))
            }
        }
        let player = RecordingLibraryPlayback()
        let tracks = feature(player).makeTrackList(scope: .all)
        await tracks.load()

        await tracks.playAll()

        #expect(player.calls == [.playAll(["t1", "t2", "t3", "t4", "t5"])])
        #expect(tracks.playback.notice == nil)
    }

    @Test("when a page fails, shuffle uses what loaded and says so")
    func shufflePartial() async throws {
        await rig.library.onTracks { _, request in
            request.offset == 0
                ? .success(Fixture.page(Fixture.tracks(1...2), total: 5, hasMore: true))
                : .failure(.offline)
        }
        let player = RecordingLibraryPlayback()
        let tracks = feature(player).makeTrackList(scope: .all)
        await tracks.load()

        await tracks.shuffle()

        #expect(player.calls == [.shuffle(["t1", "t2"])])
        #expect(
            tracks.playback.notice
                == "Couldn't load all the songs here, so only 2 songs loaded so far will play.")
    }

    @Test("when a page fails and nothing loaded is ready, only the nothing-ready notice shows")
    func shuffleNothingReady() async throws {
        await rig.library.onTracks { _, request in
            request.offset == 0
                ? .success(
                    Fixture.page([Fixture.track("t1", status: .pending)], total: 5, hasMore: true))
                : .failure(.offline)
        }
        let tracks = feature(RecordingLibraryPlayback()).makeTrackList(scope: .all)
        await tracks.load()

        await tracks.shuffle()

        #expect(tracks.playback.notice == "Nothing here is ready to play yet.")
    }

    @Test("the selected tracks go to the queue and the selection ends")
    func queueSelected() async throws {
        await rig.library.onTracks { _, _ in .success(Fixture.page(Fixture.tracks(1...3))) }
        let player = RecordingLibraryPlayback()
        let tracks = feature(player).makeTrackList(scope: .all)
        await tracks.load()
        tracks.selection.toggle("t3")
        tracks.selection.toggle("t1")

        tracks.addSelectedToQueue()

        #expect(player.calls == [.addToQueue(["t1", "t3"])])
        #expect(!tracks.selection.isSelecting)
    }

    @Test("select all picks the rows shown, and again picks none")
    func selectAll() async {
        await rig.library.onTracks { _, _ in .success(Fixture.page(Fixture.tracks(1...3))) }
        let tracks = rig.feature.makeTrackList(scope: .all)
        await tracks.load()

        #expect(!tracks.isEverythingSelected)
        tracks.toggleSelectAll()
        #expect(tracks.selection.count == 3)
        #expect(tracks.isEverythingSelected)
        tracks.toggleSelectAll()
        #expect(!tracks.selection.isSelecting)
    }

    @Test("a list with a failing first page does not claim to be complete")
    func loadAllFails() async {
        await rig.library.onTracks { _, _ in .failure(.offline) }
        let list = rig.feature.makeTrackList(scope: .all)
        #expect(!(await list.list.loadAll()))
    }
}
