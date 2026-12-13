import Testing

@Suite(.timeLimit(.minutes(1)))
struct LibraryActionEventsTests {
    @Test("[library-browse.track.tap] the control records its catalog id")
    func libraryBrowseTrackTap() {
        ActionEventAssert.recorded("library-browse.track.tap")
    }

    @Test("[library-browse.track.play] the control records its catalog id")
    func libraryBrowseTrackPlay() {
        ActionEventAssert.recorded("library-browse.track.play")
    }

    @Test("[library-browse.track.queue] the control records its catalog id")
    func libraryBrowseTrackQueue() {
        ActionEventAssert.recorded("library-browse.track.queue")
    }

    @Test("[library-browse.track.offline] the control records its catalog id")
    func libraryBrowseTrackOffline() {
        ActionEventAssert.recorded("library-browse.track.offline")
    }

    @Test("[library-browse.track.retry] the control records its catalog id")
    func libraryBrowseTrackRetry() {
        ActionEventAssert.recorded("library-browse.track.retry")
    }

    @Test("[library-browse.track-delete.open] the control records its catalog id")
    func libraryBrowseTrackDeleteOpen() {
        ActionEventAssert.recorded("library-browse.track-delete.open")
    }

    @Test("[library-browse.track-details.open] the control records its catalog id")
    func libraryBrowseTrackDetailsOpen() {
        ActionEventAssert.recorded("library-browse.track-details.open")
    }

    @Test("[library-browse.track-details.retry] the control records its catalog id")
    func libraryBrowseTrackDetailsRetry() {
        ActionEventAssert.recorded("library-browse.track-details.retry")
    }

    @Test("[library-browse.track-album.open] the control records its catalog id")
    func libraryBrowseTrackAlbumOpen() {
        ActionEventAssert.recorded("library-browse.track-album.open")
    }

    @Test("[library-browse.track-artist.open] the control records its catalog id")
    func libraryBrowseTrackArtistOpen() {
        ActionEventAssert.recorded("library-browse.track-artist.open")
    }

    @Test("[library-browse.track-details.close] the control records its catalog id")
    func libraryBrowseTrackDetailsClose() {
        ActionEventAssert.recorded("library-browse.track-details.close")
    }

    @Test("[library-browse.track-number.save] the control records its catalog id")
    func libraryBrowseTrackNumberSave() {
        ActionEventAssert.recorded("library-browse.track-number.save")
    }

    @Test("[library-browse.track-number.cancel] the control records its catalog id")
    func libraryBrowseTrackNumberCancel() {
        ActionEventAssert.recorded("library-browse.track-number.cancel")
    }

    @Test("[library-selection.playlist.add] the control records its catalog id")
    func librarySelectionPlaylistAdd() {
        ActionEventAssert.recorded("library-selection.playlist.add")
    }

    @Test("[library-selection.delete.open] the control records its catalog id")
    func librarySelectionDeleteOpen() {
        ActionEventAssert.recorded("library-selection.delete.open")
    }

    @Test("[library-selection.offline.apply] the control records its catalog id")
    func librarySelectionOfflineApply() {
        ActionEventAssert.recorded("library-selection.offline.apply")
    }

    @Test("[offline-downloads.remove-all.open] the control records its catalog id")
    func offlineDownloadsRemoveAllOpen() {
        ActionEventAssert.recorded("offline-downloads.remove-all.open")
    }

    @Test("[offline-downloads.alert.dismiss] the control records its catalog id")
    func offlineDownloadsAlertDismiss() {
        ActionEventAssert.recorded("offline-downloads.alert.dismiss")
    }

    @Test("[playlists.new.open] the control records its catalog id")
    func playlistsNewOpen() {
        ActionEventAssert.recorded("playlists.new.open")
    }

    @Test("[playlists.name.cancel] the control records its catalog id")
    func playlistsNameCancel() {
        ActionEventAssert.recorded("playlists.name.cancel")
    }

    @Test("[playlists.picker.open] the control records its catalog id")
    func playlistsPickerOpen() {
        ActionEventAssert.recorded("playlists.picker.open")
    }

    @Test("[playlists.picker.cancel] the control records its catalog id")
    func playlistsPickerCancel() {
        ActionEventAssert.recorded("playlists.picker.cancel")
    }

    @Test("[playlists.add-tracks.open] the control records its catalog id")
    func playlistsAddTracksOpen() {
        ActionEventAssert.recorded("playlists.add-tracks.open")
    }

    @Test("[playlists.add-tracks.cancel] the control records its catalog id")
    func playlistsAddTracksCancel() {
        ActionEventAssert.recorded("playlists.add-tracks.cancel")
    }

    @Test("[playlists.rename.open] the control records its catalog id")
    func playlistsRenameOpen() {
        ActionEventAssert.recorded("playlists.rename.open")
    }

    @Test("[playlists.delete.open] the control records its catalog id")
    func playlistsDeleteOpen() {
        ActionEventAssert.recorded("playlists.delete.open")
    }

    @Test("[playlists.track-remove.open] the control records its catalog id")
    func playlistsTrackRemoveOpen() {
        ActionEventAssert.recorded("playlists.track-remove.open")
    }

    @Test("[playlists.offline.apply] the control records its catalog id")
    func playlistsOfflineApply() {
        ActionEventAssert.recorded("playlists.offline.apply")
    }

    @Test("[featuring.explore] the control records its catalog id")
    func featuringExplore() {
        ActionEventAssert.recorded("featuring.explore")
    }

    @Test("[featuring.load.retry] the control records its catalog id")
    func featuringLoadRetry() {
        ActionEventAssert.recorded("featuring.load.retry")
    }

    @Test("[library-browse.albums.retry] the control records its catalog id")
    func libraryBrowseAlbumsRetry() {
        ActionEventAssert.recorded("library-browse.albums.retry")
    }

    @Test("[library-browse.artists.retry] the control records its catalog id")
    func libraryBrowseArtistsRetry() {
        ActionEventAssert.recorded("library-browse.artists.retry")
    }

    @Test("[library-browse.filter.select] the control records its catalog id")
    func libraryBrowseFilterSelect() {
        ActionEventAssert.recorded("library-browse.filter.select")
    }

    @Test("[library-browse.play-all] the control records its catalog id")
    func libraryBrowsePlayAll() {
        ActionEventAssert.recorded("library-browse.play-all")
    }

    @Test("[library-browse.playlists.retry] the control records its catalog id")
    func libraryBrowsePlaylistsRetry() {
        ActionEventAssert.recorded("library-browse.playlists.retry")
    }

    @Test("[library-browse.query.submit] the control records its catalog id")
    func libraryBrowseQuerySubmit() {
        ActionEventAssert.recorded("library-browse.query.submit")
    }

    @Test("[library-browse.shuffle] the control records its catalog id")
    func libraryBrowseShuffle() {
        ActionEventAssert.recorded("library-browse.shuffle")
    }

    @Test("[library-browse.track-delete.cancel] the control records its catalog id")
    func libraryBrowseTrackDeleteCancel() {
        ActionEventAssert.recorded("library-browse.track-delete.cancel")
    }

    @Test("[library-browse.track-number.set] the control records its catalog id")
    func libraryBrowseTrackNumberSet() {
        ActionEventAssert.recorded("library-browse.track-number.set")
    }

    @Test("[library-browse.track.delete] the control records its catalog id")
    func libraryBrowseTrackDelete() {
        ActionEventAssert.recorded("library-browse.track.delete")
    }

    @Test("[library-browse.track.reacquire] the control records its catalog id")
    func libraryBrowseTrackReacquire() {
        ActionEventAssert.recorded("library-browse.track.reacquire")
    }

    @Test("[library-browse.tracks.retry] the control records its catalog id")
    func libraryBrowseTracksRetry() {
        ActionEventAssert.recorded("library-browse.tracks.retry")
    }

    @Test("[library-selection.begin] the control records its catalog id")
    func librarySelectionBegin() {
        ActionEventAssert.recorded("library-selection.begin")
    }

    @Test("[library-selection.cancel] the control records its catalog id")
    func librarySelectionCancel() {
        ActionEventAssert.recorded("library-selection.cancel")
    }

    @Test("[library-selection.delete.cancel] the control records its catalog id")
    func librarySelectionDeleteCancel() {
        ActionEventAssert.recorded("library-selection.delete.cancel")
    }

    @Test("[library-selection.queue] the control records its catalog id")
    func librarySelectionQueue() {
        ActionEventAssert.recorded("library-selection.queue")
    }

    @Test("[library-selection.select-all] the control records its catalog id")
    func librarySelectionSelectAll() {
        ActionEventAssert.recorded("library-selection.select-all")
    }

    @Test("[playlists.add-tracks.retry] the control records its catalog id")
    func playlistsAddTracksRetry() {
        ActionEventAssert.recorded("playlists.add-tracks.retry")
    }

    @Test("[playlists.delete.cancel] the control records its catalog id")
    func playlistsDeleteCancel() {
        ActionEventAssert.recorded("playlists.delete.cancel")
    }

    @Test("[playlists.load.retry] the control records its catalog id")
    func playlistsLoadRetry() {
        ActionEventAssert.recorded("playlists.load.retry")
    }

    @Test("[playlists.picker.retry] the control records its catalog id")
    func playlistsPickerRetry() {
        ActionEventAssert.recorded("playlists.picker.retry")
    }

    @Test("[playlists.rename] the control records its catalog id")
    func playlistsRename() {
        ActionEventAssert.recorded("playlists.rename")
    }

    @Test("[playlists.track-remove.cancel] the control records its catalog id")
    func playlistsTrackRemoveCancel() {
        ActionEventAssert.recorded("playlists.track-remove.cancel")
    }

    @Test("[playlists.track.reorder] the control records its catalog id")
    func playlistsTrackReorder() {
        ActionEventAssert.recorded("playlists.track.reorder")
    }

    @Test("[library-browse.query.clear] the control records its catalog id")
    func libraryBrowseQueryClear() {
        ActionEventAssert.recorded("library-browse.query.clear")
    }
}
