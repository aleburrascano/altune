import AltuneSearch
import AltuneShared
import Foundation
import Testing

@MainActor
@Suite("An artist page shows the server's sections, in the server's order", .timeLimit(.minutes(1)))
struct ArtistPageModelTests: SearchModelSuite {
    let rig = Rig()

    private static func shown(_ view: ListView) -> String {
        switch view {
        case .loading: "loading"
        case .error(let text): "error: \(text)"
        case .pending: "pending"
        case .failed: "failed"
        case .empty: "empty"
        case .items(let hits): "items: " + hits.map(\.title).joined(separator: ", ")
        }
    }

    private func opened(
        _ reply: Result<ArtistPage, RequestFailure>
    ) async throws -> ArtistDetailModel {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        await rig.detail.set(artistPage: reply)
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))
        await model.load()
        return model
    }

    @Test("the sections are the server's, in its order, each with its own items")
    func sectionsInServerOrder() async throws {
        let model = try await opened(
            .success(
                .served([
                    ArtistSection(kind: .topSongs, items: [Fixture.track("t1")]),
                    ArtistSection(kind: .albums, items: [Fixture.album("a1")]),
                    ArtistSection(kind: .eps, items: [Fixture.album("e1")]),
                    ArtistSection(kind: .appearsOn, items: [Fixture.album("x1")]),
                ])))

        #expect(model.sections.map(\.kind) == [.topSongs, .albums, .eps, .appearsOn])
        #expect(
            model.sections.map { Self.shown($0.view) } == [
                "items: Song t1", "items: Album a1", "items: Album e1", "items: Album x1",
            ])
        #expect(model.sections.map(\.id) == [0, 1, 2, 3])
        #expect(await rig.detail.log.calls.contains(.artistPage(Fixture.source("r1"))))
    }

    @Test("a section the server marks partial says so, and the others do not")
    func partialMarked() async throws {
        let model = try await opened(
            .success(
                .served([
                    ArtistSection(kind: .topSongs, items: [Fixture.track("t1")]),
                    ArtistSection(kind: .albums, items: [Fixture.album("a1")], isPartial: true),
                ])))

        #expect(model.sections.map(\.isPartial) == [false, true])
    }

    @Test("a section with no items is shown empty, with its own words")
    func emptySection() async throws {
        let model = try await opened(
            .success(
                .served([
                    ArtistSection(kind: .topSongs, items: []),
                    ArtistSection(kind: .singles, items: [], isPartial: true),
                ])))

        #expect(model.sections.map { Self.shown($0.view) } == ["empty", "empty"])
        #expect(model.sections.map(\.isPartial) == [false, true])
        #expect(
            model.sections.map(\.kind.emptyText) == ["No top songs found.", "No albums found."])
    }

    @Test("a page with no sections shows one empty Top songs section")
    func noSections() async throws {
        let model = try await opened(.success(.served([])))

        #expect(model.sections.map(\.kind) == [.topSongs])
        #expect(model.sections.map { Self.shown($0.view) } == ["empty"])
    }

    @Test("an artist the server does not serve shows one Top songs section: the source failed")
    func unserved() async throws {
        let model = try await opened(.success(.unserved))

        #expect(model.sections.map(\.kind) == [.topSongs])
        #expect(model.sections.map { Self.shown($0.view) } == ["failed"])
    }

    @Test("a page that fails to load says why in one Top songs section, under the artist")
    func fails() async throws {
        let model = try await opened(.failure(.timedOut))

        #expect(model.sections.map(\.kind) == [.topSongs])
        #expect(
            model.sections.map { Self.shown($0.view) } == [
                "error: Couldn't load. The server took too long to answer. Try again."
            ])
        #expect(model.resolution.phase == .ready(Fixture.artist("r1")))
    }

    @Test("before the page has loaded, one Top songs section is loading")
    func loading() throws {
        let model = rig.feature.makeArtistDetail(try Rig.target(Fixture.artist("r1")))

        #expect(model.sections.map(\.kind) == [.topSongs])
        #expect(model.sections.map { Self.shown($0.view) } == ["loading"])
    }

    @Test("the whole page settles as one list of every section's items, in order")
    func pageViewCountsEverySection() async throws {
        let model = try await opened(
            .success(
                .served([
                    ArtistSection(kind: .topSongs, items: [Fixture.track("t1")]),
                    ArtistSection(kind: .live, items: []),
                    ArtistSection(
                        kind: .albums, items: [Fixture.album("a1"), Fixture.album("a2")]),
                ])))

        #expect(Self.shown(model.pageView) == "items: Song t1, Album a1, Album a2")
    }

    @Test(
        "the whole page settles empty, failed or with its error when it shows no items",
        arguments: [
            (Result<ArtistPage, RequestFailure>.success(.served([])), "empty"),
            (.success(.served([ArtistSection(kind: .eps, items: [])])), "empty"),
            (.success(.unserved), "failed"),
            (
                .failure(.timedOut),
                "error: Couldn't load. The server took too long to answer. Try again."
            ),
        ])
    func pageViewWithoutItems(
        reply: Result<ArtistPage, RequestFailure>, view: String
    ) async throws {
        let model = try await opened(reply)

        #expect(Self.shown(model.pageView) == view)
    }

    @Test("an artist page reads its sections again after a save")
    func refreshReadsAgain() async throws {
        let model = try await opened(.success(.served([])))
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.detail.set(
            artistPage: .success(.served([ArtistSection(kind: .topSongs, items: [saved])])))

        await model.refresh()

        #expect(model.sections.map { Self.shown($0.view) } == ["items: Song t1"])
    }

    @Test("each section kind has its title, as the web names it")
    func titles() {
        #expect(
            ArtistSectionKind.allCases.map(\.title) == [
                "Top songs", "Albums", "EPs", "Singles", "Live", "Compilations", "Appears on",
                "Fans also like",
            ])
    }
}
