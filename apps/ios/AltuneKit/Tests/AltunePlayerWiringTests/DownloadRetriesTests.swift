import AltuneAuthTesting
import AltuneDownload
import AltuneDownloadTesting
import AltuneLibrary
import AltuneLibraryTesting
import AltunePlayerWiring
import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Foundation
import Testing

private struct HeldAcquisition: AcquisitionPort {
    let outcome: AltuneDownload.RetryOutcome
    let retried = CallLog<String>()
    let gate = Gate()

    func retry(trackID: AltuneDownload.TrackID) async -> AltuneDownload.RetryOutcome {
        await retried.record(trackID.value)
        await gate.pass()
        return outcome
    }

    func status(trackID: AltuneDownload.TrackID) async -> StatusReport { .pending }

    func running() async -> RunningTracks? { RunningTracks(tracks: []) }
}

enum RetryPlace: String, CaseIterable, Sendable {
    case library
    case search
}

@MainActor
private struct Rig {
    private static let hit = Hit(kind: .track, title: "Midnight City") {
        $0.identityKey = "id-city"
        $0.ownership = Ownership(trackID: "city", status: .failed)
    }

    let acquisition: HeldAcquisition
    let downloads: DownloadsService
    let library: TrackActions
    let search: RowActions

    init(_ outcome: AltuneDownload.RetryOutcome = .started) {
        let clock = ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000))
        acquisition = HeldAcquisition(outcome: outcome)
        downloads = DownloadFixtures.service(scene: .failed, acquisition: acquisition)
        downloads.connect()
        library =
            LibraryFeature(
                servers: LibraryScreenFixtures.servers(),
                downloads: LibraryRetries(downloads: downloads), clock: clock, newKey: { "key" }
            ).makeTrackActions()
        search =
            SearchFeature(
                servers: ScreenFixtures.servers(library: .short),
                device: SearchDevice(
                    playback: RecordingPlayback(), downloads: SearchRetries(downloads: downloads),
                    clock: clock),
                reporting: SearchReporting()
            ).makeSearchModel().rows
    }

    var row: ShownDownload? { downloads.state.items.first }

    func retry(from place: RetryPlace) async {
        switch place {
        case .library:
            await library.retry(
                LibraryEntry(id: "city", title: "Midnight City", artist: "M83", status: .failed))
        case .search:
            await search.save(Self.hit)
        }
    }

    func refusal(in place: RetryPlace) -> String? {
        switch place {
        case .library: library.failure
        case .search: search.row(for: Self.hit, at: 0).error
        }
    }

    func searchHasAsked() async {
        for _ in 0..<5_000 where !search.isSaving(Self.hit) { await Task.yield() }
        #expect(search.isSaving(Self.hit))
        for _ in 0..<200 { await Task.yield() }
    }
}

@MainActor
@Suite("One owner sends every retry", .timeLimit(.minutes(1)))
struct DownloadRetriesTests {
    @Test(
        "a failed song retried in the library or the search moves its downloads row at once",
        arguments: RetryPlace.allCases)
    func rowFollows(place: RetryPlace) async throws {
        let rig = Rig()
        try #require(rig.row?.phase == .failed)

        let retrying = Task { await rig.retry(from: place) }
        try await rig.acquisition.retried.waitForCalls(1)
        let during = rig.row?.phase
        await rig.acquisition.gate.open()
        await retrying.value

        #expect(during == .retrying)
        #expect(rig.row?.phase == .finding)
        #expect(await rig.acquisition.retried.calls == ["city"])
    }

    @Test("one song retried in the library and in the search sends one request")
    func oneRequest() async throws {
        let rig = Rig(.refused(.paused))

        let first = Task { await rig.retry(from: .library) }
        try await rig.acquisition.retried.waitForCalls(1)
        let second = Task { await rig.retry(from: .search) }
        await rig.searchHasAsked()
        await rig.acquisition.gate.open()
        await first.value
        await second.value

        #expect(await rig.acquisition.retried.calls == ["city"])
        #expect(rig.refusal(in: .library) != nil)
        #expect(rig.refusal(in: .search) != nil)
    }

    @Test(
        "each refusal reads the same in the downloads list, the library and the search",
        arguments: RetryRefusal.allCases)
    func sameWords(refusal: RetryRefusal) async throws {
        let rig = Rig(.refused(refusal))
        await rig.acquisition.gate.open()

        await rig.retry(from: .library)
        let listed = try #require(rig.row?.refusalText)
        await rig.retry(from: .search)

        #expect(rig.refusal(in: .library) == "Midnight City: \(listed)")
        #expect(rig.refusal(in: .search) == listed)
    }
}
