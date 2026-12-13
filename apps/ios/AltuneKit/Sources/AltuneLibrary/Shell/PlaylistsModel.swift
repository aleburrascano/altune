import AltuneShared
import AltuneStrings
import Foundation
import Observation

public enum PlaylistOutcome<Value: Sendable>: Sendable {
    case done(Value)
    case rejected(String)
    case busy
}

extension PlaylistOutcome: Equatable where Value: Equatable {}

extension PlaylistOutcome {
    func map<Mapped: Sendable>(_ transform: (Value) -> Mapped) -> PlaylistOutcome<Mapped> {
        switch self {
        case .done(let value): .done(transform(value))
        case .rejected(let text): .rejected(text)
        case .busy: .busy
        }
    }

    public static var busyText: String {
        Strings.Library.Playlist.Busy.failed
    }

    public var failureText: String? {
        switch self {
        case .done: return nil
        case .rejected(let text): return text
        case .busy: return Self.busyText
        }
    }
}

@MainActor
@Observable
public final class PlaylistsModel {
    public private(set) var list: PagedList<Playlist>
    public private(set) var sort = LibrarySort.recent
    public private(set) var isBusy = false

    @ObservationIgnored private let server: any PlaylistsServer
    @ObservationIgnored private let newKey: @Sendable () -> String
    @ObservationIgnored private var pendingCreate: (name: String, key: String)?
    @ObservationIgnored private let signals: LibrarySignals

    init(
        server: any PlaylistsServer,
        newKey: @escaping @Sendable () -> String,
        signals: LibrarySignals = .silent
    ) {
        self.server = server
        self.newKey = newKey
        self.signals = signals
        list = Self.makeList(server: server, sort: .recent)
        list.onNextPage = signals.listEndNear
    }

    public func setSort(_ sort: LibrarySort) {
        guard sort != self.sort else { return }
        self.sort = sort
        list = Self.makeList(server: server, sort: sort)
        list.onNextPage = signals.listEndNear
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
        let finish = signals.playlistChange(.create)
        let key = keyForCreate(name)
        let playlist: Playlist
        do throws(RequestFailure) {
            playlist = try await server.create(name: name, idempotencyKey: key)
        } catch {
            finish(false)
            return .rejected(
                Strings.Library.Playlist.CreateNamed.failed(name: name, reason: error.reason))
        }
        finish(true)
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
        let failed = {
            Strings.Library.Playlist.RenameNamed.failed(name: playlist.name, reason: $0)
        }
        return await change(.rename, failed) { () throws(RequestFailure) in
            try await server.rename(id: playlist.id, to: name)
        }
    }

    public func delete(_ playlist: Playlist) async -> PlaylistOutcome<Void> {
        guard !isBusy else { return .busy }
        isBusy = true
        defer { isBusy = false }
        let finish = signals.playlistChange(.delete)
        do throws(RequestFailure) {
            try await server.delete(id: playlist.id)
        } catch {
            guard error.isGone else {
                finish(false)
                return .rejected(
                    Strings.Library.Playlist.DeleteNamed.failed(
                        name: playlist.name, reason: error.reason))
            }
        }
        finish(true)
        list.remove(ids: [playlist.id])
        return .done(())
    }

    public func addTracks(
        _ trackIDs: [String],
        to playlist: Playlist
    ) async -> PlaylistOutcome<AddOutcome> {
        guard !trackIDs.isEmpty else {
            return .rejected(Strings.Library.AddToPlaylist.None.failed)
        }
        let failed = { Strings.Library.AddToPlaylist.Named.failed(name: playlist.name, reason: $0) }
        return await change(.add, failed) { () throws(RequestFailure) in
            try await server.addTracks(trackIDs, to: playlist.id)
        }
    }

    public func removeTracks(
        _ trackIDs: [String],
        from playlist: Playlist
    ) async -> PlaylistOutcome<Int> {
        guard !trackIDs.isEmpty else {
            return .rejected(Strings.Library.Playlist.RemoveTrack.None.failed)
        }
        let failed = {
            Strings.Library.Playlist.RemoveFromNamed.failed(name: playlist.name, reason: $0)
        }
        return await change(.remove, failed) { () throws(RequestFailure) -> Int in
            try await server.removeTracks(trackIDs, from: playlist.id)
        }
    }

    public func reorder(
        _ trackIDs: [String],
        in playlist: Playlist
    ) async -> PlaylistOutcome<Void> {
        let failed = {
            Strings.Library.Playlist.Reorder.failed(name: playlist.name, reason: $0)
        }
        return await change(.reorder, failed) { () throws(RequestFailure) in
            try await server.reorder(trackIDs, in: playlist.id)
        }
    }

    private func keyForCreate(_ name: String) -> String {
        if let pendingCreate, pendingCreate.name == name { return pendingCreate.key }
        let key = newKey()
        pendingCreate = (name, key)
        return key
    }

    private func change<Value: Sendable>(
        _ kind: PlaylistChangeKind,
        _ failed: (String) -> String,
        _ work: () async throws(RequestFailure) -> Value
    ) async -> PlaylistOutcome<Value> {
        guard !isBusy else { return .busy }
        isBusy = true
        defer { isBusy = false }
        let finish = signals.playlistChange(kind)
        let value: Value
        do throws(RequestFailure) {
            value = try await work()
        } catch {
            finish(false)
            return .rejected(failed(error.reason))
        }
        finish(true)
        await list.refresh()
        return .done(value)
    }
}
