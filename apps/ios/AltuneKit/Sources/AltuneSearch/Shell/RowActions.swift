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
    @ObservationIgnored var showsList: @MainActor () -> Bool = { true }
    @ObservationIgnored private let signals: SearchSignals

    private var errors = RowErrors()
    public private(set) var notice: String?

    @ObservationIgnored private let marks: FavoriteMarks
    @ObservationIgnored private let library: any LibraryServer
    @ObservationIgnored private let playback: any PlaybackPort
    private var busySaves: Set<SaveKey> = []
    private var unreadSaves: Set<SaveKey> = []
    private var awaitingRead: Set<SaveKey> = []
    private var readFailed: Set<SaveKey> = []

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
        ResultRowValue(
            hit: hit, at: index, saveState: saveState(of: hit),
            favorite: FavoriteMark(isOn: isFavorite(hit), isBusy: marks.isBusy(hit.favoriteKey)),
            detail: DetailTarget(hit: hit, searchID: originID()), error: error(for: hit))
    }

    package func isFavorite(_ hit: Hit) -> Bool {
        marks.isOn(hit.favoriteKey)
    }

    public func isSaving(_ hit: Hit) -> Bool {
        SaveGuard.isSaving(
            hit, isBusy: busySaves.contains(hit.saveKey),
            isUnread: unreadSaves.contains(hit.saveKey))
    }

    package func saveState(of hit: Hit) -> SaveState {
        SaveGuard.state(of: hit, isSaving: isSaving(hit))
    }

    public func unreleasedRow(_ hit: UnreleasedHit) -> UnreleasedRowValue {
        let plain = UnreleasedRowValue(hit)
        return plain.shown(failure: error(for: plain.saveHit), isSaving: isSaving(plain.saveHit))
    }

    public func loadFavorites() async {
        let failure = await marks.fetch()
        errors.set(
            .favoriteList,
            failure.flatMap { FailureMessage.text($0, Strings.Favorites.Load.failed(reason:)) })
    }

    public func toggleFavorite(_ hit: Hit) async {
        guard let key = hit.favoriteKey, marks.begin(key) else { return }
        errors.set(.favorite(key), nil)
        defer { marks.end(key) }
        if !marks.isLoaded, let failure = await marks.fetch() {
            errors.set(
                .favorite(key),
                FailureMessage.text(failure) {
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
                FailureMessage.text(error) {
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
        readFailed.remove(key)
        var added = false
        var wrote = false
        do throws(RequestFailure) {
            if isRetry(hit), let ownership = hit.ownership {
                signals.retryRequested(ownership.trackID)
                errors.set(
                    .save(key),
                    try await library.retryDownload(trackID: ownership.trackID).message)
                wrote = true
            } else {
                let saved = try await addTrack(hit, key: key)
                signals.trackCreated(key, saved.id)
                if let searchID = originID() { signals.resultAdded(hit, searchID) }
                added = true
                wrote = true
            }
        } catch {
            errors.set(.save(key), hit.saveFailure(error))
        }
        var unread: RequestFailure?
        if let onLibraryChange {
            if SaveGuard.guardsAdded(added, showsList: showsList()) { unreadSaves.insert(key) }
            if wrote { awaitingRead.insert(key) }
            unread = await onLibraryChange(hit)
        }
        busySaves.remove(key)
        let rowUnread = awaitingRead.remove(key) != nil
        let hasMessage = errors.message(for: .save(key)) != nil
        let text = SaveGuard.readFailureText(unread, isRowUnread: rowUnread, hasMessage: hasMessage)
        if let text {
            errors.set(.save(key), text)
            readFailed.insert(key)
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
        SaveGuard.canSave(hit, isSaving: isSaving(hit))
    }

    package func guardAdded(_ hits: [Hit]) {
        guard showsList() else { return }
        for hit in hits { unreadSaves.insert(hit.saveKey) }
    }

    package func rowsRead(_ hits: [Hit]) {
        for key in hits.map(\.saveKey) {
            unreadSaves.remove(key)
            awaitingRead.remove(key)
            if readFailed.remove(key) != nil { errors.set(.save(key), nil) }
        }
    }

    package func rowsRead(unreleased hits: [UnreleasedHit]) {
        rowsRead(hits.map { UnreleasedRowValue($0).saveHit })
    }

    public func isRetry(_ hit: Hit) -> Bool {
        hit.isRetry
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
}
