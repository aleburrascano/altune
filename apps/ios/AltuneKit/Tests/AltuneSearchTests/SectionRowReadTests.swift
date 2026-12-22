import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

enum ArtistSection: CaseIterable, Sendable {
    case topTracks
    case unreleased
}

private let leak = UnreleasedHit(
    identityKey: "leak", title: "Leak", artistName: "Daft Punk",
    audioLinks: [Fixture.source("leak")])

@MainActor
@Suite(
    "A saved row whose read failed waits for the section that lists it to read it again",
    .timeLimit(.minutes(1)))
struct SectionRowReadTests {
    let rig = Rig()

    @Test(
        "an unreleased song saved from the results stops saving once their unreleased read shows it"
    )
    func resultsUnreleasedReadsTheSavedRow() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in [leak] }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        let target = model.rows.unreleasedRow(leak).saveHit
        await rig.search.onUnreleased { _ in .failure(.refused(.server)) }
        await ended { await model.rows.save(target) }
        let savingBefore = model.rows.isSaving(target)
        await rig.search.onUnreleased { _ in [leak] }

        await ended { await results.refresh() }
        results.stopPolling()

        #expect(savingBefore)
        #expect(!model.rows.isSaving(target))
    }

    @Test(
        "an unreleased song saved from an artist's unreleased list stops saving once the list shows it"
    )
    func unreleasedListReadsTheSavedRow() async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [leak])))
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
        await ended { await model.load() }
        let target = model.actions.unreleasedRow(leak).saveHit
        await rig.detail.set(unreleased: .failure(.refused(.server)))
        await ended { await model.actions.save(target) }
        let savingBefore = model.actions.isSaving(target)
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [leak])))

        await ended { await model.refresh() }
        model.stop()

        #expect(savingBefore)
        #expect(!model.actions.isSaving(target))
    }

    @Test(
        "a row saved from an artist's page stops saving once the section that lists it reads it",
        arguments: ArtistSection.allCases)
    func artistSectionReadsTheSavedRow(_ section: ArtistSection) async throws {
        let artist = Fixture.artist("r1")
        let track = Fixture.track("t1")
        let content = ArtistContent(topTracks: HitList(items: [track]), albums: HitList(items: []))
        let unreleased = UnreleasedList(items: [leak])
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        await rig.detail.set(content: .success(content))
        await rig.detail.set(unreleased: .success(unreleased))
        let model = rig.feature.makeArtistDetail(try #require(DetailTarget(hit: artist)))
        await ended { await model.load() }
        let target =
            switch section {
            case .topTracks: track
            case .unreleased: model.rows.unreleasedRow(leak).saveHit
            }
        await rig.detail.set(content: .failure(.refused(.server)))
        await rig.detail.set(unreleased: .failure(.refused(.server)))
        await ended { await model.rows.save(target) }
        let savingBefore = model.rows.isSaving(target)
        await rig.detail.set(content: .success(content))
        await rig.detail.set(unreleased: .success(unreleased))

        await ended { await model.refresh() }

        #expect(savingBefore)
        #expect(!model.rows.isSaving(target))
    }
}
