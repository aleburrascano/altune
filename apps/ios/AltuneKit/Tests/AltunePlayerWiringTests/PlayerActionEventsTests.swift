import AltunePlayback
import AltunePlayerWiring
import AltuneTelemetry
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct PlayerActionEventsTests {
    private static let recorded: [(String, ActionName)] = [
        ("[player-ui.player.open]", .playerUiPlayerOpen),
        ("[player-ui.player.close]", .playerUiPlayerClose),
        ("[player-ui.transport.previous]", .playerUiTransportPrevious),
        ("[player-ui.transport.toggle]", .playerUiTransportToggle),
        ("[player-ui.transport.next]", .playerUiTransportNext),
        ("[player-ui.playback.retry]", .playerUiPlaybackRetry),
        ("[player-ui.seek.set]", .playerUiSeekSet),
        ("[player-ui.shuffle.toggle]", .playerUiShuffleToggle),
        ("[player-ui.repeat.cycle]", .playerUiRepeatCycle),
        ("[player-ui.queue.open]", .playerUiQueueOpen),
        ("[player-ui.source.open]", .playerUiSourceOpen),
        ("[player-ui.options.open]", .playerUiOptionsOpen),
        ("[player-ui.lyrics.open]", .playerUiLyricsOpen),
        ("[player-ui.lyrics.back]", .playerUiLyricsBack),
        ("[player-ui.lyrics.seek-line]", .playerUiLyricsSeekLine),
        ("[player-ui.lyrics.retry]", .playerUiLyricsRetry),
        ("[queue.item.play]", .queueItemPlay),
        ("[queue.item.earlier]", .queueItemEarlier),
        ("[queue.item.later]", .queueItemLater),
        ("[queue.item.remove]", .queueItemRemove),
        ("[queue.sheet.close]", .queueSheetClose),
        ("[rate-sleep-volume.rate.set]", .rateSleepVolumeRateSet),
        ("[rate-sleep-volume.sleep.set]", .rateSleepVolumeSleepSet),
        ("[rate-sleep-volume.volume.set]", .rateSleepVolumeVolumeSet),
        ("[rate-sleep-volume.sheet.close]", .rateSleepVolumeSheetClose),
        ("[album-detail.load.retry]", .albumDetailLoadRetry),
        ("[album-detail.list.retry]", .albumDetailListRetry),
        ("[artist-detail.load.retry]", .artistDetailLoadRetry),
        ("[artist-detail.list.retry]", .artistDetailListRetry),
        ("[artist-unreleased.load.retry]", .artistUnreleasedLoadRetry),
        ("[artist-unreleased.list.retry]", .artistUnreleasedListRetry),
        ("[track-detail.load.retry]", .trackDetailLoadRetry),
        ("[track-detail.list.retry]", .trackDetailListRetry),
        ("[discover.library.retry]", .discoverLibraryRetry),
        ("[discover.recent.retry]", .discoverRecentRetry),
        ("[featuring.load.retry]", .featuringLoadRetry),
        ("[library-browse.tracks.retry]", .libraryBrowseTracksRetry),
        ("[library-browse.albums.retry]", .libraryBrowseAlbumsRetry),
        ("[library-browse.artists.retry]", .libraryBrowseArtistsRetry),
        ("[library-browse.playlists.retry]", .libraryBrowsePlaylistsRetry),
        ("[library-browse.track-delete.cancel]", .libraryBrowseTrackDeleteCancel),
        ("[library-selection.delete.cancel]", .librarySelectionDeleteCancel),
        ("[playlists.load.retry]", .playlistsLoadRetry),
        ("[playlists.picker.retry]", .playlistsPickerRetry),
        ("[playlists.add-tracks.retry]", .playlistsAddTracksRetry),
        ("[playlists.delete.cancel]", .playlistsDeleteCancel),
        ("[playlists.track-remove.cancel]", .playlistsTrackRemoveCancel),
        ("[settings.clear-history.confirm]", .settingsClearHistoryConfirm),
        ("[settings.clear-history.cancel]", .settingsClearHistoryCancel),
    ]

    @Test("a player, queue, retry or cancel control sends action_performed named by its catalog id")
    func namedByCatalogID() {
        for (tag, action) in Self.recorded {
            let id = String(tag.dropFirst().dropLast())
            let event = ClientEvent.buildActionPerformed(action: action)
            #expect(event.type == .actionPerformed, Comment(rawValue: tag))
            #expect(event.payload == ["action": .string(id)], Comment(rawValue: tag))
        }
    }

    @Test("every player control is recorded as the catalog action of the button that shows it")
    func playerControlActions() {
        #expect(PlayerControl.play.catalogAction == .playerUiTransportToggle)
        #expect(PlayerControl.pause.catalogAction == .playerUiTransportToggle)
        #expect(PlayerControl.replay.catalogAction == .playerUiTransportToggle)
        #expect(PlayerControl.retry.catalogAction == .playerUiPlaybackRetry)
        #expect(PlayerControl.skip.catalogAction == .playerUiTransportNext)
    }

    @Test("every queue menu choice is recorded as earlier, later or remove")
    func queueMenuActions() {
        #expect(QueueMenu.Action.moveToTop.catalogAction == .queueItemEarlier)
        #expect(QueueMenu.Action.moveUp.catalogAction == .queueItemEarlier)
        #expect(QueueMenu.Action.moveDown.catalogAction == .queueItemLater)
        #expect(QueueMenu.Action.remove.catalogAction == .queueItemRemove)
    }
}
