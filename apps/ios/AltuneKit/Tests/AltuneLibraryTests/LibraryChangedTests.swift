import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct LibraryChangedTests {
    let rig = Rig()

    @Test("a screen reloads only when the generation moved after it first looked")
    func watchSeesOnlyRealChanges() {
        #expect(looks(at: [0, 0, 1, 1, 3]) == [false, false, true, false, true])
    }

    @Test("a screen that first appears after earlier changes does not reload at once")
    func lateScreenDoesNotReload() {
        #expect(looks(at: [4, 4]) == [false, false])
    }

    @Test("asking whether it changed does not record the answer")
    func askingDoesNotRecord() {
        var watch = ChangeWatch()
        watch.record(1)

        #expect(watch.hasChanged(to: 2))
        #expect(watch.hasChanged(to: 2))
        watch.record(2)
        #expect(!watch.hasChanged(to: 2))
    }

    private func looks(at generations: [Int]) -> [Bool] {
        var watch = ChangeWatch()
        return generations.map { generation in
            let changed = watch.hasChanged(to: generation)
            watch.record(generation)
            return changed
        }
    }

    @Test("a library change makes the list read again, and a failed read keeps its rows")
    func libraryTracksFollowTheServer() async throws {
        await rig.library.onTracks { _, _ in .success(Fixture.page([Fixture.track("t1")])) }
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let tracks = try #require(model.tracks)
        #expect(tracks.list.items == [Fixture.track("t1")])

        await rig.library.onTracks { _, _ in
            .success(Fixture.page([Fixture.track("t2"), Fixture.track("t1")]))
        }
        await model.refresh()
        #expect(tracks.list.items == [Fixture.track("t2"), Fixture.track("t1")])

        await rig.library.onTracks { _, _ in .failure(.offline) }
        await model.refresh()
        #expect(tracks.list.items == [Fixture.track("t2"), Fixture.track("t1")])
    }

    @Test("the featuring page reads again the same way")
    func featuringFollowsTheServer() async throws {
        await rig.library.onFeaturing { _ in
            .success(FeaturingList(items: [Fixture.track("t1")], total: 1))
        }
        let featuring = rig.feature.makeFeaturing(FeaturedArtist(name: "Ann"))
        await featuring.load()

        await rig.library.onFeaturing { _ in
            .success(FeaturingList(items: [Fixture.track("t1"), Fixture.track("t2")], total: 2))
        }
        await featuring.refresh()

        #expect(featuring.tracks.map(\.id) == ["t1", "t2"])
    }
}
