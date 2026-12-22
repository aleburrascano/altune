import AltuneShared
import AltuneStrings
import Foundation
import Observation

@MainActor
@Observable
public final class RowActions {
    @ObservationIgnored private let list: RowList
    @ObservationIgnored private let signals: SearchSignals

    private var errors = RowErrors()
    public private(set) var notice: String?

    @ObservationIgnored private let marks: FavoriteMarks
    @ObservationIgnored private let library: any LibraryServer
    @ObservationIgnored private let playback: any PlaybackPort
    private var busySaves: Set<SaveKey> = []
    private var unreadSaves: Set<SaveKey> = []
    private var awaitingRead: Set<SaveKey> = []
    @ObservationIgnored private let saves: WriteMarks<SaveKey>

    init(feature: SearchFeature, list: RowList) {
        saves = WriteMarks(readClock: feature.readClock)
        marks = feature.marks
        library = feature.servers.library
        playback = feature.playback
        signals = feature.signals
        self.list = list
    }

    package var failure: String? {
        errors.latest
    }

    public var listFailure: String? {
        errors.message(for: .favoriteList)
    }

    package func error(for hit: Hit) -> String? {
        errors.message(save: hit.saveKey, favorite: hit.favoriteKey)
    }

    public func row(for hit: Hit, at index: Int) -> ResultRowValue {
        ResultRowValue(
            hit: hit, at: index, saveState: saveState(of: hit),
            favorite: FavoriteMark(isOn: isFavorite(hit), isBusy: marks.isBusy(hit.favoriteKey)),
            detail: DetailTarget(hit: hit, searchID: list.originID()), error: error(for: hit))
    }

    package func isFavorite(_ hit: Hit) -> Bool {
        marks.isOn(hit.favoriteKey)
    }

    public func isSaving(_ hit: Hit) -> Bool {
        SaveGuard.isSaving(hit, busy: busySaves, unread: unreadSaves)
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
        errors.set(.favoriteList, FailureMessage.favoritesLoad(after: failure, shown: listFailure))
    }

    public func toggleFavorite(_ hit: Hit) async {
        guard let key = hit.favoriteKey, marks.begin(key) else { return }
        errors.set(.favorite(key), nil)
        defer { marks.end(key) }
        if !marks.isLoaded, let failure = await marks.fetch() {
            errors.set(.favorite(key), hit.favoriteFailure(failure, adding: true))
            return
        }
        let ref = FavoriteRef(
            kind: hit.kind, title: hit.title, subtitle: hit.subtitle, imageURL: hit.imageURL,
            source: hit.favoriteSource)
        if isFavorite(hit) {
            let failure = await marks.remove(ref, key: key, showsFirst: true)
            errors.set(.favorite(key), hit.favoriteMessage(removed: failure))
        } else {
            let answer = await marks.add(ref, key: key)
            errors.set(.favorite(key), hit.favoriteMessage(added: answer))
        }
        let failure = await marks.fetch()
        if let failure { signals.report(.readFavorites, failure) }
        errors.set(.favoriteList, FailureMessage.favoritesLoad(after: failure, shown: listFailure))
    }

    public func save(_ hit: Hit) async {
        let key = hit.saveKey
        guard canSave(hit) else { return }
        busySaves.insert(key)
        if SaveGuard.showsBusy(hit) { signals.rowShowsBusy(key) }
        errors.set(.save(key), nil)
        let sent = await saves.write(key) { writing in await send(hit, key: key, writing) }
        if SaveGuard.guardsAdded(sent.added, showsList: list.isShown()) { unreadSaves.insert(key) }
        if sent.wrote { awaitingRead.insert(key) }
        let unread = await list.readAfterChange(hit)
        busySaves.remove(key)
        let rowUnread = awaitingRead.remove(key) != nil
        let hasMessage = errors.message(for: .save(key)) != nil
        let text = SaveGuard.readFailureText(unread, isRowUnread: rowUnread, hasMessage: hasMessage)
        errors.setReadFailure(key, text)
        if sent.added { signals.rowShowsAdded(key) }
    }

    private func send(_ hit: Hit, key: SaveKey, _ writing: Writing) async -> SaveSent {
        do throws(RequestFailure) {
            if isRetry(hit), let ownership = hit.ownership {
                signals.retryRequested(ownership.trackID)
                errors.set(
                    .save(key),
                    try await library.retryDownload(trackID: ownership.trackID, writing).message)
                return SaveSent(added: false, wrote: true)
            }
            let saved = try await addTrack(hit, key: key, writing)
            signals.trackCreated(key, saved.id)
            if let searchID = list.originID() { signals.resultAdded(hit, searchID) }
            return SaveSent(added: true, wrote: true)
        } catch {
            errors.set(.save(key), hit.saveFailure(error))
            return SaveSent(added: false, wrote: false)
        }
    }

    private func addTrack(
        _ hit: Hit, key: SaveKey, _ writing: Writing
    ) async throws(RequestFailure) -> SavedTrack {
        do {
            return try await library.addTrack(NewTrack(hit: hit), writing)
        } catch {
            signals.addFailed(key, AddFailure(error))
            throw error
        }
    }

    package func canSave(_ hit: Hit) -> Bool {
        SaveGuard.canSave(hit, isSaving: isSaving(hit))
    }

    package func saveAll(_ hits: [Hit], _ send: (Writing) async -> [Hit]) async -> [Hit] {
        let added = await saves.writeAll(hits.map(\.saveKey), send)
        for key in SaveGuard.guarded(added, showsList: list.isShown()) { unreadSaves.insert(key) }
        return added
    }

    package func rowsRead(_ hits: [Hit], asked: ReadAsked) {
        for key in saves.answered(by: asked, among: hits.map(\.saveKey)) {
            unreadSaves.remove(key)
            awaitingRead.remove(key)
            errors.clearReadFailure(key)
        }
    }

    package func rowsRead(unreleased hits: [UnreleasedHit], asked: ReadAsked) {
        rowsRead(hits.map(\.saveHit), asked: asked)
    }

    package func rowsRead(_ hit: Hit, asked: ReadAsked) {
        rowsRead([hit], asked: asked)
    }

    package func rowsRead(_ list: HitList, asked: ReadAsked) {
        rowsRead(list.items, asked: asked)
    }

    package func rowsRead(_ content: ArtistContent, asked: ReadAsked) {
        rowsRead(content.hits, asked: asked)
    }

    package func rowsRead(_ list: UnreleasedList, asked: ReadAsked) {
        rowsRead(unreleased: list.items, asked: asked)
    }

    public func isRetry(_ hit: Hit) -> Bool {
        hit.isRetry
    }

    public var originSearchID: SearchID? {
        list.originID()
    }

    public func play(_ hit: Hit) {
        play(PlayRequest.hit(hit, from: list.originID()))
    }

    public func play(_ tracks: [PlayTrack]) {
        play(PlayRequest.tracks(tracks, from: list.originID()))
    }

    private func play(_ request: PlayRequest?) {
        guard let request else { return }
        notice = playback.play(request).notice
    }
}

struct RowList {
    let originID: @MainActor () -> SearchID?
    let isShown: @MainActor () -> Bool
    let readAfterChange: @MainActor @Sendable (_ changed: Hit) async -> RequestFailure?
}

private struct SaveSent {
    let added: Bool
    let wrote: Bool
}
