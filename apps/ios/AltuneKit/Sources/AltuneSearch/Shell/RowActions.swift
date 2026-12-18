import AltuneShared
import AltuneStrings
import Foundation
import Observation

@MainActor
@Observable
public final class RowActions {
    @ObservationIgnored var onLibraryChange:
        (@MainActor @Sendable (_ changed: Hit) async -> RequestFailure?)?
    @ObservationIgnored var originID: @MainActor () -> SearchID?
    @ObservationIgnored private let signals: SearchSignals

    private var errors = RowErrors()
    public private(set) var notice: String?

    @ObservationIgnored private let marks: FavoriteMarks
    @ObservationIgnored private let library: any LibraryServer
    @ObservationIgnored private let playback: any PlaybackPort
    private var busySaves: Set<SaveKey> = []

    init(
        marks: FavoriteMarks,
        library: any LibraryServer,
        playback: any PlaybackPort,
        signals: SearchSignals,
        originID: @escaping @MainActor () -> SearchID?
    ) {
        self.marks = marks
        self.library = library
        self.playback = playback
        self.signals = signals
        self.originID = originID
    }

    package var failure: String? {
        errors.latest
    }

    public var listFailure: String? {
        errors.message(for: .favoriteList)
    }

    package func error(for hit: Hit) -> String? {
        errors.message(for: .save(hit.saveKey))
            ?? hit.favoriteKey.flatMap { errors.message(for: .favorite($0)) }
    }

    public func row(for hit: Hit, at index: Int) -> ResultRowValue {
        let state = saveState(of: hit)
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
                    isEnabled: state.isActionable,
                    state: state,
                    explanation: state.explanation)
                : nil,
            favorite: ResultRowValue.Favorite(
                text: isOn
                    ? Strings.Search.Favorite.Added.status : Strings.Search.Favorite.Add.action,
                label: isOn
                    ? Strings.Search.Favorite.Remove.label(title: hit.title)
                    : Strings.Search.Favorite.Add.label(title: hit.title),
                isOn: isOn,
                isEnabled: hit.favoriteKey != nil && !marks.isBusy(hit.favoriteKey),
                isWorking: marks.isBusy(hit.favoriteKey)),
            error: error(for: hit)
        )
    }

    package func isFavorite(_ hit: Hit) -> Bool {
        marks.isOn(hit.favoriteKey)
    }

    public func isSaving(_ hit: Hit) -> Bool {
        busySaves.contains(hit.saveKey)
    }

    package func saveState(of hit: Hit) -> SaveState {
        isSaving(hit) ? .saving : hit.saveState
    }

    public func unreleasedRow(_ hit: UnreleasedHit) -> UnreleasedRowValue {
        let plain = UnreleasedRowValue(hit)
        let row = plain.failing(error(for: plain.saveHit))
        return isSaving(row.saveHit) ? row.saving() : row
    }

    public func loadFavorites() async {
        let failure = await marks.fetch()
        errors.set(
            .favoriteList,
            failure.flatMap { Self.message($0, Strings.Favorites.Load.failed(reason:)) })
    }

    public func toggleFavorite(_ hit: Hit) async {
        guard let key = hit.favoriteKey, marks.begin(key) else { return }
        errors.set(.favorite(key), nil)
        defer { marks.end(key) }
        if !marks.isLoaded, let failure = await marks.fetch() {
            errors.set(
                .favorite(key),
                Self.message(failure) {
                    Strings.Search.Favorite.Item.failed(title: hit.title, reason: $0)
                })
            return
        }
        errors.set(.favoriteList, nil)
        let adding = !isFavorite(hit)
        adding ? marks.showAdded(key) : marks.showRemoved(key)
        do throws(RequestFailure) {
            let ref = FavoriteRef(
                kind: hit.kind, title: hit.title, subtitle: hit.subtitle, imageURL: hit.imageURL,
                source: hit.favoriteSource)
            if !adding {
                try await marks.favorites.remove(ref)
            } else if try await marks.favorites.add(ref) == .full {
                marks.showRemoved(key)
                errors.set(.favorite(key), Strings.Search.Favorite.Full.failed)
            }
        } catch {
            adding ? marks.showRemoved(key) : marks.showAdded(key)
            errors.set(
                .favorite(key),
                Self.message(error) {
                    adding
                        ? Strings.Search.Favorite.Item.failed(title: hit.title, reason: $0)
                        : Strings.Search.Favorite.Remove.failed(title: hit.title, reason: $0)
                })
        }
        if let failure = await marks.fetch() { signals.report(.readFavorites, failure) }
    }

    public func save(_ hit: Hit) async {
        let key = hit.saveKey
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
        var unread: RequestFailure?
        if let onLibraryChange { unread = await onLibraryChange(hit) }
        busySaves.remove(key)
        if let unread, errors.message(for: .save(key)) == nil {
            errors.set(
                .save(key), Self.message(unread, Strings.Search.Save.Refresh.failed(reason:)))
        }
        if added { signals.rowShowsAdded(key) }
    }

    private func addTrack(_ hit: Hit, key: SaveKey) async throws(RequestFailure) -> SavedTrack {
        do {
            return try await library.addTrack(NewTrack(hit: hit))
        } catch {
            signals.addFailed(key, AddFailure(error))
            throw error
        }
    }

    package func canSave(_ hit: Hit) -> Bool {
        hit.saveState.isActionable && !busySaves.contains(hit.saveKey)
    }

    public func isRetry(_ hit: Hit) -> Bool {
        hit.saveState == .failed && hit.ownership != nil
    }

    public var originSearchID: SearchID? {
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
}
