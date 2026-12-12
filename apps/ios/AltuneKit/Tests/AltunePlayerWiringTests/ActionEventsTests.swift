import AltunePlayerWiring
import AltuneTelemetry
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct ActionEventsTests {
    private static let recorded: [(String, ActionName)] = [
        ("[library-browse.filter.select]", .libraryBrowseFilterSelect),
        ("[library-browse.query.submit]", .libraryBrowseQuerySubmit),
        ("[library-browse.play-all]", .libraryBrowsePlayAll),
        ("[library-browse.shuffle]", .libraryBrowseShuffle),
        ("[library-browse.track.delete]", .libraryBrowseTrackDelete),
        ("[library-selection.begin]", .librarySelectionBegin),
        ("[library-selection.cancel]", .librarySelectionCancel),
        ("[library-selection.select-all]", .librarySelectionSelectAll),
        ("[library-selection.delete.confirm]", .librarySelectionDeleteConfirm),
        ("[library-selection.queue]", .librarySelectionQueue),
        ("[playlists.create]", .playlistsCreate),
        ("[playlists.rename]", .playlistsRename),
        ("[playlists.delete]", .playlistsDelete),
        ("[featuring.explore]", .featuringExplore),
        ("[acquisition.list.open]", .acquisitionListOpen),
        ("[discover.suggestion.pick]", .discoverSuggestionPick),
        ("[discover.retry]", .discoverRetry),
        ("[track-detail.featuring.open]", .trackDetailFeaturingOpen),
        ("[artist-detail.unreleased.open]", .artistDetailUnreleasedOpen),
        ("[artist-detail.wrong-album.report]", .artistDetailWrongAlbumReport),
        ("[library-browse.track.reacquire]", .libraryBrowseTrackReacquire),
        ("[discover.filter.select]", .discoverFilterSelect),
        ("[discover.recent.pick]", .discoverRecentPick),
        ("[discover.recent.clear]", .discoverRecentClear),
        ("[discover.more.load]", .discoverMoreLoad),
        ("[discover.favorite.toggle]", .discoverFavoriteToggle),
        ("[album-detail.tracks.save-all]", .albumDetailTracksSaveAll),
        ("[artist-unreleased.check-again]", .artistUnreleasedCheckAgain),
        ("[artist-unreleased.versions.open]", .artistUnreleasedVersionsOpen),
    ]

    private static func expectRecorded(_ id: String) {
        guard let action = ActionName(rawValue: id) else {
            Issue.record("\(id) is not an action name")
            return
        }
        let event = ClientEvent.buildActionPerformed(action: action)
        #expect(event.type == .actionPerformed, Comment(rawValue: id))
        #expect(event.payload == ["action": .string(id)], Comment(rawValue: id))
    }

    @Test("a control with no event of its own sends action_performed named by its catalog id")
    func namedByCatalogID() {
        for (tag, action) in Self.recorded {
            let id = String(tag.dropFirst().dropLast())
            let event = ClientEvent.buildActionPerformed(action: action)
            #expect(event.type == .actionPerformed, Comment(rawValue: tag))
            #expect(event.payload == ["action": .string(id)], Comment(rawValue: tag))
        }
    }

    @Test("[queue.clear] the control records its catalog id")
    func queueClear() {
        Self.expectRecorded("queue.clear")
    }

    @Test("[queue.clear-all] the control records its catalog id")
    func queueClearAll() {
        Self.expectRecorded("queue.clear-all")
    }

    @Test("[acquisition.list.close] the control records its catalog id")
    func acquisitionListClose() {
        Self.expectRecorded("acquisition.list.close")
    }

    @Test("[album-detail.tracks.play-all] the control records its catalog id")
    func albumDetailTracksPlayAll() {
        Self.expectRecorded("album-detail.tracks.play-all")
    }

    @Test("[app-shell.session.retry] the control records its catalog id")
    func appShellSessionRetry() {
        Self.expectRecorded("app-shell.session.retry")
    }

    @Test("[artist-unreleased.versions.close] the control records its catalog id")
    func artistUnreleasedVersionsClose() {
        Self.expectRecorded("artist-unreleased.versions.close")
    }

    @Test("[artist-unreleased.version.play] the control records its catalog id")
    func artistUnreleasedVersionPlay() {
        Self.expectRecorded("artist-unreleased.version.play")
    }

    @Test("[artist-unreleased.version.save] the control records its catalog id")
    func artistUnreleasedVersionSave() {
        Self.expectRecorded("artist-unreleased.version.save")
    }

    @Test("[discover.result.play] the control records its catalog id")
    func discoverResultPlay() {
        Self.expectRecorded("discover.result.play")
    }

    @Test("[discover.result.retry] the control records its catalog id")
    func discoverResultRetry() {
        Self.expectRecorded("discover.result.retry")
    }

    @Test("[discover.query.clear] the control records its catalog id")
    func discoverQueryClear() {
        Self.expectRecorded("discover.query.clear")
    }

    @Test("[discover.original.search] the control records its catalog id")
    func discoverOriginalSearch() {
        Self.expectRecorded("discover.original.search")
    }

    @Test("[discover.see-all.open] the control records its catalog id")
    func discoverSeeAllOpen() {
        Self.expectRecorded("discover.see-all.open")
    }

    @Test("[discover.recent-clear.open] the control records its catalog id")
    func discoverRecentClearOpen() {
        Self.expectRecorded("discover.recent-clear.open")
    }

    @Test("[library-browse.track.tap] the control records its catalog id")
    func libraryBrowseTrackTap() {
        Self.expectRecorded("library-browse.track.tap")
    }

    @Test("[library-browse.track.play] the control records its catalog id")
    func libraryBrowseTrackPlay() {
        Self.expectRecorded("library-browse.track.play")
    }

    @Test("[library-browse.track.queue] the control records its catalog id")
    func libraryBrowseTrackQueue() {
        Self.expectRecorded("library-browse.track.queue")
    }

    @Test("[library-browse.track.offline] the control records its catalog id")
    func libraryBrowseTrackOffline() {
        Self.expectRecorded("library-browse.track.offline")
    }

    @Test("[library-browse.track.retry] the control records its catalog id")
    func libraryBrowseTrackRetry() {
        Self.expectRecorded("library-browse.track.retry")
    }

    @Test("[library-browse.track-delete.open] the control records its catalog id")
    func libraryBrowseTrackDeleteOpen() {
        Self.expectRecorded("library-browse.track-delete.open")
    }

    @Test("[library-browse.track-number.save] the control records its catalog id")
    func libraryBrowseTrackNumberSave() {
        Self.expectRecorded("library-browse.track-number.save")
    }

    @Test("[library-browse.track-number.cancel] the control records its catalog id")
    func libraryBrowseTrackNumberCancel() {
        Self.expectRecorded("library-browse.track-number.cancel")
    }

    @Test("[library-selection.playlist.add] the control records its catalog id")
    func librarySelectionPlaylistAdd() {
        Self.expectRecorded("library-selection.playlist.add")
    }

    @Test("[library-selection.delete.open] the control records its catalog id")
    func librarySelectionDeleteOpen() {
        Self.expectRecorded("library-selection.delete.open")
    }

    @Test("[library-selection.offline.apply] the control records its catalog id")
    func librarySelectionOfflineApply() {
        Self.expectRecorded("library-selection.offline.apply")
    }

    @Test("[offline-downloads.remove-all.open] the control records its catalog id")
    func offlineDownloadsRemoveAllOpen() {
        Self.expectRecorded("offline-downloads.remove-all.open")
    }

    @Test("[offline-downloads.alert.dismiss] the control records its catalog id")
    func offlineDownloadsAlertDismiss() {
        Self.expectRecorded("offline-downloads.alert.dismiss")
    }

    @Test("[playlists.new.open] the control records its catalog id")
    func playlistsNewOpen() {
        Self.expectRecorded("playlists.new.open")
    }

    @Test("[playlists.name.cancel] the control records its catalog id")
    func playlistsNameCancel() {
        Self.expectRecorded("playlists.name.cancel")
    }

    @Test("[playlists.picker.open] the control records its catalog id")
    func playlistsPickerOpen() {
        Self.expectRecorded("playlists.picker.open")
    }

    @Test("[playlists.picker.cancel] the control records its catalog id")
    func playlistsPickerCancel() {
        Self.expectRecorded("playlists.picker.cancel")
    }

    @Test("[playlists.add-tracks.open] the control records its catalog id")
    func playlistsAddTracksOpen() {
        Self.expectRecorded("playlists.add-tracks.open")
    }

    @Test("[playlists.add-tracks.cancel] the control records its catalog id")
    func playlistsAddTracksCancel() {
        Self.expectRecorded("playlists.add-tracks.cancel")
    }

    @Test("[playlists.rename.open] the control records its catalog id")
    func playlistsRenameOpen() {
        Self.expectRecorded("playlists.rename.open")
    }

    @Test("[playlists.delete.open] the control records its catalog id")
    func playlistsDeleteOpen() {
        Self.expectRecorded("playlists.delete.open")
    }

    @Test("[playlists.track-remove.open] the control records its catalog id")
    func playlistsTrackRemoveOpen() {
        Self.expectRecorded("playlists.track-remove.open")
    }

    @Test("[playlists.offline.apply] the control records its catalog id")
    func playlistsOfflineApply() {
        Self.expectRecorded("playlists.offline.apply")
    }

    @Test("[settings.clear-history.open] the control records its catalog id")
    func settingsClearHistoryOpen() {
        Self.expectRecorded("settings.clear-history.open")
    }

    @Test("[settings.sign-out.open] the control records its catalog id")
    func settingsSignOutOpen() {
        Self.expectRecorded("settings.sign-out.open")
    }

    @Test("[sign-in.password.reveal] the control records its catalog id")
    func signInPasswordReveal() {
        Self.expectRecorded("sign-in.password.reveal")
    }

    @Test("[track-detail.track.play] the control records its catalog id")
    func trackDetailTrackPlay() {
        Self.expectRecorded("track-detail.track.play")
    }

    @Test("[acquisition.list.open] the control records its catalog id")
    func acquisitionListOpen() {
        Self.expectRecorded("acquisition.list.open")
    }

    @Test("[album-detail.list.retry] the control records its catalog id")
    func albumDetailListRetry() {
        Self.expectRecorded("album-detail.list.retry")
    }

    @Test("[album-detail.load.retry] the control records its catalog id")
    func albumDetailLoadRetry() {
        Self.expectRecorded("album-detail.load.retry")
    }

    @Test("[album-detail.tracks.save-all] the control records its catalog id")
    func albumDetailTracksSaveAll() {
        Self.expectRecorded("album-detail.tracks.save-all")
    }

    @Test("[app-shell.password-notice.dismiss] the control records its catalog id")
    func appShellPasswordNoticeDismiss() {
        Self.expectRecorded("app-shell.password-notice.dismiss")
    }

    @Test("[artist-detail.list.retry] the control records its catalog id")
    func artistDetailListRetry() {
        Self.expectRecorded("artist-detail.list.retry")
    }

    @Test("[artist-detail.load.retry] the control records its catalog id")
    func artistDetailLoadRetry() {
        Self.expectRecorded("artist-detail.load.retry")
    }

    @Test("[artist-detail.unreleased.open] the control records its catalog id")
    func artistDetailUnreleasedOpen() {
        Self.expectRecorded("artist-detail.unreleased.open")
    }

    @Test("[artist-detail.wrong-album.report] the control records its catalog id")
    func artistDetailWrongAlbumReport() {
        Self.expectRecorded("artist-detail.wrong-album.report")
    }

    @Test("[artist-unreleased.check-again] the control records its catalog id")
    func artistUnreleasedCheckAgain() {
        Self.expectRecorded("artist-unreleased.check-again")
    }

    @Test("[artist-unreleased.list.retry] the control records its catalog id")
    func artistUnreleasedListRetry() {
        Self.expectRecorded("artist-unreleased.list.retry")
    }

    @Test("[artist-unreleased.load.retry] the control records its catalog id")
    func artistUnreleasedLoadRetry() {
        Self.expectRecorded("artist-unreleased.load.retry")
    }

    @Test("[artist-unreleased.versions.open] the control records its catalog id")
    func artistUnreleasedVersionsOpen() {
        Self.expectRecorded("artist-unreleased.versions.open")
    }

    @Test("[discover.favorite.toggle] the control records its catalog id")
    func discoverFavoriteToggle() {
        Self.expectRecorded("discover.favorite.toggle")
    }

    @Test("[discover.filter.select] the control records its catalog id")
    func discoverFilterSelect() {
        Self.expectRecorded("discover.filter.select")
    }

    @Test("[discover.library.retry] the control records its catalog id")
    func discoverLibraryRetry() {
        Self.expectRecorded("discover.library.retry")
    }

    @Test("[discover.more.load] the control records its catalog id")
    func discoverMoreLoad() {
        Self.expectRecorded("discover.more.load")
    }

    @Test("[discover.recent.clear] the control records its catalog id")
    func discoverRecentClear() {
        Self.expectRecorded("discover.recent.clear")
    }

    @Test("[discover.recent.pick] the control records its catalog id")
    func discoverRecentPick() {
        Self.expectRecorded("discover.recent.pick")
    }

    @Test("[discover.recent.retry] the control records its catalog id")
    func discoverRecentRetry() {
        Self.expectRecorded("discover.recent.retry")
    }

    @Test("[discover.retry] the control records its catalog id")
    func discoverRetry() {
        Self.expectRecorded("discover.retry")
    }

    @Test("[discover.suggestion.pick] the control records its catalog id")
    func discoverSuggestionPick() {
        Self.expectRecorded("discover.suggestion.pick")
    }

    @Test("[track-detail.featuring.open] the control records its catalog id")
    func trackDetailFeaturingOpen() {
        Self.expectRecorded("track-detail.featuring.open")
    }

    @Test("[track-detail.list.retry] the control records its catalog id")
    func trackDetailListRetry() {
        Self.expectRecorded("track-detail.list.retry")
    }

    @Test("[track-detail.load.retry] the control records its catalog id")
    func trackDetailLoadRetry() {
        Self.expectRecorded("track-detail.load.retry")
    }

    @Test("[featuring.explore] the control records its catalog id")
    func featuringExplore() {
        Self.expectRecorded("featuring.explore")
    }

    @Test("[featuring.load.retry] the control records its catalog id")
    func featuringLoadRetry() {
        Self.expectRecorded("featuring.load.retry")
    }

    @Test("[library-browse.albums.retry] the control records its catalog id")
    func libraryBrowseAlbumsRetry() {
        Self.expectRecorded("library-browse.albums.retry")
    }

    @Test("[library-browse.artists.retry] the control records its catalog id")
    func libraryBrowseArtistsRetry() {
        Self.expectRecorded("library-browse.artists.retry")
    }

    @Test("[library-browse.filter.select] the control records its catalog id")
    func libraryBrowseFilterSelect() {
        Self.expectRecorded("library-browse.filter.select")
    }

    @Test("[library-browse.play-all] the control records its catalog id")
    func libraryBrowsePlayAll() {
        Self.expectRecorded("library-browse.play-all")
    }

    @Test("[library-browse.playlists.retry] the control records its catalog id")
    func libraryBrowsePlaylistsRetry() {
        Self.expectRecorded("library-browse.playlists.retry")
    }

    @Test("[library-browse.query.submit] the control records its catalog id")
    func libraryBrowseQuerySubmit() {
        Self.expectRecorded("library-browse.query.submit")
    }

    @Test("[library-browse.shuffle] the control records its catalog id")
    func libraryBrowseShuffle() {
        Self.expectRecorded("library-browse.shuffle")
    }

    @Test("[library-browse.track-delete.cancel] the control records its catalog id")
    func libraryBrowseTrackDeleteCancel() {
        Self.expectRecorded("library-browse.track-delete.cancel")
    }

    @Test("[library-browse.track-number.set] the control records its catalog id")
    func libraryBrowseTrackNumberSet() {
        Self.expectRecorded("library-browse.track-number.set")
    }

    @Test("[library-browse.track.delete] the control records its catalog id")
    func libraryBrowseTrackDelete() {
        Self.expectRecorded("library-browse.track.delete")
    }

    @Test("[library-browse.track.reacquire] the control records its catalog id")
    func libraryBrowseTrackReacquire() {
        Self.expectRecorded("library-browse.track.reacquire")
    }

    @Test("[library-browse.tracks.retry] the control records its catalog id")
    func libraryBrowseTracksRetry() {
        Self.expectRecorded("library-browse.tracks.retry")
    }

    @Test("[library-selection.begin] the control records its catalog id")
    func librarySelectionBegin() {
        Self.expectRecorded("library-selection.begin")
    }

    @Test("[library-selection.cancel] the control records its catalog id")
    func librarySelectionCancel() {
        Self.expectRecorded("library-selection.cancel")
    }

    @Test("[library-selection.delete.cancel] the control records its catalog id")
    func librarySelectionDeleteCancel() {
        Self.expectRecorded("library-selection.delete.cancel")
    }

    @Test("[library-selection.queue] the control records its catalog id")
    func librarySelectionQueue() {
        Self.expectRecorded("library-selection.queue")
    }

    @Test("[library-selection.select-all] the control records its catalog id")
    func librarySelectionSelectAll() {
        Self.expectRecorded("library-selection.select-all")
    }

    @Test("[playlists.add-tracks.retry] the control records its catalog id")
    func playlistsAddTracksRetry() {
        Self.expectRecorded("playlists.add-tracks.retry")
    }

    @Test("[playlists.delete.cancel] the control records its catalog id")
    func playlistsDeleteCancel() {
        Self.expectRecorded("playlists.delete.cancel")
    }

    @Test("[playlists.load.retry] the control records its catalog id")
    func playlistsLoadRetry() {
        Self.expectRecorded("playlists.load.retry")
    }

    @Test("[playlists.picker.retry] the control records its catalog id")
    func playlistsPickerRetry() {
        Self.expectRecorded("playlists.picker.retry")
    }

    @Test("[playlists.rename] the control records its catalog id")
    func playlistsRename() {
        Self.expectRecorded("playlists.rename")
    }

    @Test("[playlists.track-remove.cancel] the control records its catalog id")
    func playlistsTrackRemoveCancel() {
        Self.expectRecorded("playlists.track-remove.cancel")
    }

    @Test("[playlists.track.reorder] the control records its catalog id")
    func playlistsTrackReorder() {
        Self.expectRecorded("playlists.track.reorder")
    }

    @Test("[player-ui.lyrics.back] the control records its catalog id")
    func playerUiLyricsBack() {
        Self.expectRecorded("player-ui.lyrics.back")
    }

    @Test("[player-ui.lyrics.open] the control records its catalog id")
    func playerUiLyricsOpen() {
        Self.expectRecorded("player-ui.lyrics.open")
    }

    @Test("[player-ui.lyrics.retry] the control records its catalog id")
    func playerUiLyricsRetry() {
        Self.expectRecorded("player-ui.lyrics.retry")
    }

    @Test("[player-ui.lyrics.seek-line] the control records its catalog id")
    func playerUiLyricsSeekLine() {
        Self.expectRecorded("player-ui.lyrics.seek-line")
    }

    @Test("[player-ui.options.open] the control records its catalog id")
    func playerUiOptionsOpen() {
        Self.expectRecorded("player-ui.options.open")
    }

    @Test("[player-ui.playback.retry] the control records its catalog id")
    func playerUiPlaybackRetry() {
        Self.expectRecorded("player-ui.playback.retry")
    }

    @Test("[player-ui.player.close] the control records its catalog id")
    func playerUiPlayerClose() {
        Self.expectRecorded("player-ui.player.close")
    }

    @Test("[player-ui.player.open] the control records its catalog id")
    func playerUiPlayerOpen() {
        Self.expectRecorded("player-ui.player.open")
    }

    @Test("[player-ui.queue.open] the control records its catalog id")
    func playerUiQueueOpen() {
        Self.expectRecorded("player-ui.queue.open")
    }

    @Test("[player-ui.repeat.cycle] the control records its catalog id")
    func playerUiRepeatCycle() {
        Self.expectRecorded("player-ui.repeat.cycle")
    }

    @Test("[player-ui.seek.set] the control records its catalog id")
    func playerUiSeekSet() {
        Self.expectRecorded("player-ui.seek.set")
    }

    @Test("[player-ui.shuffle.toggle] the control records its catalog id")
    func playerUiShuffleToggle() {
        Self.expectRecorded("player-ui.shuffle.toggle")
    }

    @Test("[player-ui.transport.next] the control records its catalog id")
    func playerUiTransportNext() {
        Self.expectRecorded("player-ui.transport.next")
    }

    @Test("[player-ui.transport.previous] the control records its catalog id")
    func playerUiTransportPrevious() {
        Self.expectRecorded("player-ui.transport.previous")
    }

    @Test("[player-ui.transport.toggle] the control records its catalog id")
    func playerUiTransportToggle() {
        Self.expectRecorded("player-ui.transport.toggle")
    }

    @Test("[queue.item.earlier] the control records its catalog id")
    func queueItemEarlier() {
        Self.expectRecorded("queue.item.earlier")
    }

    @Test("[queue.item.later] the control records its catalog id")
    func queueItemLater() {
        Self.expectRecorded("queue.item.later")
    }

    @Test("[queue.item.play] the control records its catalog id")
    func queueItemPlay() {
        Self.expectRecorded("queue.item.play")
    }

    @Test("[queue.item.remove] the control records its catalog id")
    func queueItemRemove() {
        Self.expectRecorded("queue.item.remove")
    }

    @Test("[queue.sheet.close] the control records its catalog id")
    func queueSheetClose() {
        Self.expectRecorded("queue.sheet.close")
    }

    @Test("[rate-sleep-volume.rate.set] the control records its catalog id")
    func rateSleepVolumeRateSet() {
        Self.expectRecorded("rate-sleep-volume.rate.set")
    }

    @Test("[rate-sleep-volume.sheet.close] the control records its catalog id")
    func rateSleepVolumeSheetClose() {
        Self.expectRecorded("rate-sleep-volume.sheet.close")
    }

    @Test("[rate-sleep-volume.sleep.set] the control records its catalog id")
    func rateSleepVolumeSleepSet() {
        Self.expectRecorded("rate-sleep-volume.sleep.set")
    }

    @Test("[rate-sleep-volume.volume.set] the control records its catalog id")
    func rateSleepVolumeVolumeSet() {
        Self.expectRecorded("rate-sleep-volume.volume.set")
    }

    @Test("[settings.backfill.run] the control records its catalog id")
    func settingsBackfillRun() {
        Self.expectRecorded("settings.backfill.run")
    }

    @Test("[settings.clear-history.cancel] the control records its catalog id")
    func settingsClearHistoryCancel() {
        Self.expectRecorded("settings.clear-history.cancel")
    }

    @Test("[settings.clear-history.confirm] the control records its catalog id")
    func settingsClearHistoryConfirm() {
        Self.expectRecorded("settings.clear-history.confirm")
    }

    @Test("the recorder sends the action it is asked to perform")
    func recorderSends() {
        let sent = Sent()
        let recorder = TelemetryRecorder(
            actionEvent: { ClientEvent.buildActionPerformed(action: $0) },
            send: { sent.add($0) })

        recorder.perform(.libraryBrowseShuffle)

        #expect(sent.events.map(\.type) == [.actionPerformed])
    }
}

private final class Sent: @unchecked Sendable {
    private let lock = NSLock()
    private var stored: [ClientEvent] = []

    var events: [ClientEvent] {
        lock.lock()
        defer { lock.unlock() }
        return stored
    }

    func add(_ event: ClientEvent) {
        lock.lock()
        defer { lock.unlock() }
        stored.append(event)
    }
}
