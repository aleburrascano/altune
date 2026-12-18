import AltuneShared
import AltuneStrings
import Foundation
import Observation

@MainActor
@Observable
public final class RowActions {
    @ObservationIgnored var onLibraryChange: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored var originID: @MainActor () -> String?
    @ObservationIgnored private let signals: SearchSignals

    private var errors = RowErrors()
    public private(set) var notice: String?

    @ObservationIgnored private let favorites: any FavoritesServer
    @ObservationIgnored private let library: any LibraryServer
    @ObservationIgnored private let playback: any PlaybackPort
    private var favoriteEntries: [FavoriteEntry]?
    private var busyFavorites: Set<String> = []
    private var busySaves: Set<String> = []
    @ObservationIgnored private var listsAsked = 0
    @ObservationIgnored private var listShown = 0

    init(
        favorites: any FavoritesServer,
        library: any LibraryServer,
        playback: any PlaybackPort,
        signals: SearchSignals,
        originID: @escaping @MainActor () -> String?
    ) {
        self.favorites = favorites
        self.library = library
        self.playback = playback
        self.signals = signals
        self.originID = originID
    }

    public var failure: String? {
        errors.latest
    }

    public func row(for hit: Hit, at index: Int) -> ResultRowValue {
        let state = isSaving(hit) ? SaveState.saving : hit.saveState
        let isOn = isFavorite(hit)
        let owned = hit.playableTrack != nil
        return ResultRowValue(
            id: hit.listID(at: index),
            hit: hit,
            title: hit.title,
            line: hit.lineWithDuration,
            imageURL: hit.imageURL,
            isRound: hit.kind == .artist,
            libraryNote: hit.libraryCountText,
            detail: DetailTarget(hit: hit, searchID: originID()),
            play: hit.canPlay
                ? ResultRowValue.Play(
                    text: owned
                        ? Strings.Library.Track.Play.action : Strings.Search.Hit.Preview.action,
                    label: owned
                        ? Strings.Library.Track.Play.label(title: hit.title)
                        : Strings.Search.Hit.Preview.label(title: hit.title))
                : nil,
            save: hit.kind == .track
                ? ResultRowValue.Save(
                    text: state.text,
                    label: state.label(for: hit.title),
                    isEnabled: state.isActionable)
                : nil,
            favorite: ResultRowValue.Favorite(
                text: isOn
                    ? Strings.Search.Favorite.Added.status : Strings.Search.Favorite.Add.action,
                label: isOn
                    ? Strings.Search.Favorite.Remove.label(title: hit.title)
                    : Strings.Search.Favorite.Add.label(title: hit.title),
                isOn: isOn,
                isEnabled: !hit.favoriteKey.isEmpty && !busyFavorites.contains(hit.favoriteKey),
                isWorking: busyFavorites.contains(hit.favoriteKey))
        )
    }

    package func isFavorite(_ hit: Hit) -> Bool {
        guard !hit.favoriteKey.isEmpty, let favoriteEntries else { return false }
        return favoriteEntries.contains { $0.key == hit.favoriteKey }
    }

    public func isSaving(_ hit: Hit) -> Bool {
        busySaves.contains(Self.saveKey(hit))
    }

    public func loadFavorites() async {
        let failure = await fetchFavorites()
        errors.set(
            .favoriteList,
            failure.flatMap { Self.message($0, Strings.Favorites.Load.failed(reason:)) })
    }

    public func toggleFavorite(_ hit: Hit) async {
        let key = hit.favoriteKey
        guard !key.isEmpty, !busyFavorites.contains(key) else { return }
        busyFavorites.insert(key)
        errors.set(.favorite(key), nil)
        defer { busyFavorites.remove(key) }
        if favoriteEntries == nil, let failure = await fetchFavorites() {
            errors.set(
                .favorite(key), Self.message(failure, Strings.Search.Favorite.failed(reason:)))
            return
        }
        errors.set(.favoriteList, nil)
        let adding = !isFavorite(hit)
        adding ? showAdded(hit) : showRemoved(hit)
        do throws(RequestFailure) {
            let ref = FavoriteRef(
                kind: hit.kind, title: hit.title, subtitle: hit.subtitle, imageURL: hit.imageURL,
                source: hit.favoriteSource)
            if !adding {
                try await favorites.remove(ref)
            } else if try await favorites.add(ref) == .full {
                showRemoved(hit)
                errors.set(.favorite(key), Strings.Search.Favorite.Full.failed)
            }
        } catch {
            adding ? showRemoved(hit) : showAdded(hit)
            errors.set(.favorite(key), Self.message(error, Strings.Search.Favorite.failed(reason:)))
        }
        if let failure = await fetchFavorites() { signals.report(.readFavorites, failure) }
    }

    public func save(_ hit: Hit) async {
        let key = Self.saveKey(hit)
        guard canSave(hit) else { return }
        busySaves.insert(key)
        if !isRetry(hit) { signals.rowShowsBusy(key) }
        errors.set(.save(key), nil)
        let retrying = hit.saveState == .failed
        var added = false
        do throws(RequestFailure) {
            if isRetry(hit), let ownership = hit.ownership {
                signals.retryRequested(ownership.trackID)
                errors.set(
                    .save(key),
                    Self.message(try await library.retryDownload(trackID: ownership.trackID)))
            } else {
                let saved = try await addTrack(hit, key: key)
                signals.trackCreated(key, saved.id)
                if let searchID = originID() { signals.resultAdded(hit, searchID) }
                added = true
            }
        } catch {
            errors.set(
                .save(key),
                retrying
                    ? Self.message(error, Strings.Search.Save.Retry.failed(reason:))
                    : Self.message(error, Strings.Search.Save.failed(reason:)))
        }
        busySaves.remove(key)
        await onLibraryChange?()
        if added { signals.rowShowsAdded(key) }
    }

    private func addTrack(_ hit: Hit, key: String) async throws(RequestFailure) -> SavedTrack {
        do {
            return try await library.addTrack(NewTrack(hit: hit))
        } catch {
            signals.addFailed(key, AddFailure(error))
            throw error
        }
    }

    package func canSave(_ hit: Hit) -> Bool {
        hit.saveState.isActionable && !busySaves.contains(Self.saveKey(hit))
    }

    public func isRetry(_ hit: Hit) -> Bool {
        hit.saveState == .failed && hit.ownership != nil
    }

    public var originSearchID: String? {
        originID()
    }

    public func play(_ hit: Hit) {
        if let track = hit.playableTrack {
            play([track])
        } else if let url = hit.previewURL {
            notice = playback.play(.preview(url: url, title: hit.title)).notice
        }
    }

    public func play(_ tracks: [PlayTrack]) {
        guard !tracks.isEmpty else { return }
        let origin = originID()
        notice = playback.play(.library(tracks: tracks.map { $0.found(in: origin) })).notice
    }

    private func fetchFavorites() async -> RequestFailure? {
        listsAsked += 1
        let asked = listsAsked
        do throws(RequestFailure) {
            let entries = try await favorites.list().entries
            guard asked > listShown else { return nil }
            listShown = asked
            favoriteEntries = entries
            return nil
        } catch {
            return error
        }
    }

    private func showAdded(_ hit: Hit) {
        showRemoved(hit)
        favoriteEntries?.append(
            FavoriteEntry(
                key: hit.favoriteKey,
                kind: hit.kind,
                title: hit.title,
                subtitle: hit.subtitle,
                imageURL: hit.imageURL))
    }

    private func showRemoved(_ hit: Hit) {
        favoriteEntries = (favoriteEntries ?? []).filter { $0.key != hit.favoriteKey }
    }

    private static func message(_ outcome: RetryOutcome) -> String? {
        switch outcome {
        case .started:
            return nil
        case .notFailed:
            return Strings.Download.Retry.NotFailed.failed
        case .gone:
            return Strings.Download.Retry.Gone.failed
        }
    }

    private static func message(
        _ failure: RequestFailure, _ failed: (String) -> String
    ) -> String? {
        failure == .cancelled ? nil : failed(failure.reason)
    }

    package static func saveKey(_ hit: Hit) -> String {
        hit.identityKey ?? hit.favoriteKey
    }
}
