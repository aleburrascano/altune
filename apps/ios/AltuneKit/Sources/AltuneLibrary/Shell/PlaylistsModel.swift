import AltuneShared
import Foundation
import Observation

public enum PlaylistOutcome<Value: Sendable>: Sendable {
    case done(Value)
    /// Not done; the text says why and what to do next.
    case rejected(String)
    /// Another change is in flight; nothing was sent.
    case busy
}

extension PlaylistOutcome: Equatable where Value: Equatable {}

/// Making, renaming, filling, emptying and deleting playlists. One change at a time, so a second
/// tap while one is in flight sends nothing. Adding and removing are one batch call each.
@MainActor
@Observable
public final class PlaylistsModel {
    public private(set) var list: PagedList<Playlist>
    public private(set) var sort = LibrarySort.recent
    public private(set) var isBusy = false

    @ObservationIgnored private let server: any PlaylistsServer
    @ObservationIgnored private let newKey: @Sendable () -> String
    /// The key of a create that has not succeeded yet. The same name keeps the same key, so a
    /// retry after a lost answer makes no second playlist.
    @ObservationIgnored private var pendingCreate: (name: String, key: String)?

    init(server: any PlaylistsServer, newKey: @escaping @Sendable () -> String) {
        self.server = server
        self.newKey = newKey
        list = Self.makeList(server: server, sort: .recent)
    }

    /// Lists the playlists in this order (`recent` or `az`) from the first page.
    public func setSort(_ sort: LibrarySort) {
        guard sort != self.sort else { return }
        self.sort = sort
        list = Self.makeList(server: server, sort: sort)
    }

    private static func makeList(
        server: any PlaylistsServer,
        sort: LibrarySort
    ) -> PagedList<Playlist> {
        PagedList { offset throws(RequestFailure) in
            let page = try await server.list(PlaylistListRequest(sort: sort, offset: offset))
            return Chunk(
                items: page.items,
                hasMore: !page.items.isEmpty && offset + page.items.count < page.total)
        }
    }

    public func create(
        name raw: String,
        adding trackIDs: [String] = []
    ) async -> PlaylistOutcome<CreatedPlaylist> {
        let name: String
        switch PlaylistRules.checkName(raw) {
        case .problem(let problem):
            return .rejected(problem)
        case .valid(let checked):
            name = checked
        }
        guard !isBusy else { return .busy }
        isBusy = true
        defer { isBusy = false }
        let key = keyForCreate(name)
        let playlist: Playlist
        do throws(RequestFailure) {
            playlist = try await server.create(name: name, idempotencyKey: key)
        } catch {
            return .rejected(error.message(whileTrying: "create \(name)"))
        }
        pendingCreate = nil
        var created = CreatedPlaylist(playlist: playlist, outcome: nil, addFailed: false)
        if !trackIDs.isEmpty {
            do throws(RequestFailure) {
                let outcome = try await server.addTracks(trackIDs, to: playlist.id)
                created = CreatedPlaylist(playlist: playlist, outcome: outcome, addFailed: false)
            } catch {
                created = CreatedPlaylist(playlist: playlist, outcome: nil, addFailed: true)
            }
        }
        await list.refresh()
        return .done(created)
    }

    public func rename(_ playlist: Playlist, to raw: String) async -> PlaylistOutcome<Playlist> {
        let name: String
        switch PlaylistRules.checkName(raw, current: playlist.name) {
        case .problem(let problem):
            return .rejected(problem)
        case .valid(let checked):
            name = checked
        }
        return await change("rename \(playlist.name)") { () throws(RequestFailure) in
            try await server.rename(id: playlist.id, to: name)
        }
    }

    /// A playlist that is already gone counts as deleted.
    public func delete(_ playlist: Playlist) async -> PlaylistOutcome<Void> {
        guard !isBusy else { return .busy }
        isBusy = true
        defer { isBusy = false }
        do throws(RequestFailure) {
            try await server.delete(id: playlist.id)
        } catch {
            // Already gone is what the person asked for.
            guard error.isGone else {
                return .rejected(error.message(whileTrying: "delete \(playlist.name)"))
            }
        }
        list.remove(ids: [playlist.id])
        return .done(())
    }

    public func addTracks(
        _ trackIDs: [String],
        to playlist: Playlist
    ) async -> PlaylistOutcome<AddOutcome> {
        guard !trackIDs.isEmpty else { return .rejected("Choose a track to add.") }
        return await change("add to \(playlist.name)") { () throws(RequestFailure) in
            try await server.addTracks(trackIDs, to: playlist.id)
        }
    }

    public func removeTracks(
        _ trackIDs: [String],
        from playlist: Playlist
    ) async -> PlaylistOutcome<Void> {
        guard !trackIDs.isEmpty else { return .rejected("Choose a track to remove.") }
        return await change("remove from \(playlist.name)") { () throws(RequestFailure) in
            try await server.removeTracks(trackIDs, from: playlist.id)
        }
    }

    private func keyForCreate(_ name: String) -> String {
        if let pendingCreate, pendingCreate.name == name { return pendingCreate.key }
        let key = newKey()
        pendingCreate = (name, key)
        return key
    }

    private func change<Value: Sendable>(
        _ action: String,
        _ work: () async throws(RequestFailure) -> Value
    ) async -> PlaylistOutcome<Value> {
        guard !isBusy else { return .busy }
        isBusy = true
        defer { isBusy = false }
        let value: Value
        do throws(RequestFailure) {
            value = try await work()
        } catch {
            return .rejected(error.message(whileTrying: action))
        }
        await list.refresh()
        return .done(value)
    }
}

/// One playlist and its tracks.
@MainActor
@Observable
public final class PlaylistDetailModel {
    public private(set) var state: Load<PlaylistDetail> = .loading

    @ObservationIgnored private let id: String
    @ObservationIgnored private let server: any PlaylistsServer

    init(id: String, server: any PlaylistsServer) {
        self.id = id
        self.server = server
    }

    public func load() async {
        state = .loading
        await fetch()
    }

    public func loadIfNeeded() async {
        guard state.value == nil else { return }
        await load()
    }

    /// Reads it again after a change, keeping what is shown if the read fails.
    public func refresh() async {
        guard state.value != nil else { return await load() }
        if let detail = try? await server.detail(id: id) {
            state = .loaded(detail)
        }
    }

    private func fetch() async {
        do throws(RequestFailure) {
            state = .loaded(try await server.detail(id: id))
        } catch {
            state = error == .cancelled ? .loading : .failed(error)
        }
    }
}
