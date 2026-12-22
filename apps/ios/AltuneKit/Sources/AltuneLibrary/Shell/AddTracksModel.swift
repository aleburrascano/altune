import AltuneShared
import Foundation
import Observation

@MainActor
@Observable
public final class AddTracksModel {
    public static let debounce: TimeInterval = 0.3

    public private(set) var tracks: TrackListModel
    public private(set) var chosen: [String] = []
    private var adding = ActionState<String>.idle

    @ObservationIgnored private let feature: LibraryFeature
    @ObservationIgnored private let page: PlaylistDetailModel
    @ObservationIgnored private var searched: String?

    init(feature: LibraryFeature, page: PlaylistDetailModel) {
        self.feature = feature
        self.page = page
        tracks = feature.makeTrackList(scope: .all)
    }

    public var isAdding: Bool { adding.isRunning }
    public var failure: String? { adding.failure }

    public func isChosen(_ id: String) -> Bool {
        chosen.contains(id)
    }

    public func toggle(_ id: String) {
        if let index = chosen.firstIndex(of: id) {
            chosen.remove(at: index)
        } else {
            chosen.append(id)
        }
    }

    public func search(_ text: String) async {
        if !text.isEmpty {
            let deadline = feature.clock.now().addingTimeInterval(Self.debounce)
            guard (try? await feature.clock.sleep(until: deadline)) != nil else { return }
        }
        let query = LibraryText.searchable(text)
        guard searched != query else { return }
        searched = query
        tracks.stopPolling()
        let next = feature.makeTrackList(scope: .all, query: query)
        tracks = next
        await next.load()
    }

    public func add() async -> String? {
        guard !isAdding, !chosen.isEmpty else { return nil }
        adding = .running
        let outcome = await page.add(chosen)
        adding = ActionState(endedWith: outcome.failureText)
        guard case .done(let result) = outcome else { return nil }
        return PlaylistRules.addedText(result, playlistName: page.playlist?.name ?? "")
    }

    public func stopPolling() {
        tracks.stopPolling()
    }
}
