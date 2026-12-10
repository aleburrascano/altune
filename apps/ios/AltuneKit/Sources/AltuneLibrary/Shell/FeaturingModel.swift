import AltuneShared
import Observation

/// The library tracks an artist is featured on. The server finds them from the artist's name or
/// ids; a link carrying neither cannot be asked about, so it never calls.
@MainActor
@Observable
public final class FeaturingModel {
    public let artist: FeaturedArtist
    public private(set) var state: Load<FeaturingList> = .loading
    public let actions: TrackActions

    @ObservationIgnored private let library: any LibraryContentServer

    init(artist: FeaturedArtist, library: any LibraryContentServer) {
        self.artist = artist
        self.library = library
        actions = TrackActions(library: library)
        actions.onDeleted = { [weak self] id in self?.drop(id) }
        actions.onRetried = { [weak self] _ in await self?.refresh() }
    }

    /// True when the link has no name and no id, so there is nothing to look up.
    public var linkIsIncomplete: Bool {
        !artist.isIdentified
    }

    public func load() async {
        guard !linkIsIncomplete else { return }
        state = .loading
        do throws(RequestFailure) {
            state = .loaded(try await library.featuring(artist))
        } catch {
            state = error == .cancelled ? .loading : .failed(error)
        }
    }

    public func loadIfNeeded() async {
        guard state.value == nil else { return }
        await load()
    }

    /// Reads it again, keeping what is shown if the read fails.
    public func refresh() async {
        guard state.value != nil else { return await load() }
        if let list = try? await library.featuring(artist) {
            state = .loaded(list)
        }
    }

    private func drop(_ id: String) {
        guard let list = state.value else { return }
        let kept = list.items.filter { $0.id != id }
        state = .loaded(FeaturingList(items: kept, total: max(list.total - 1, kept.count)))
    }
}
