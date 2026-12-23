import Testing

@Suite(.timeLimit(.minutes(1)))
struct SearchActionEventsTests {
    @Test("[acquisition.list.close] the control records its catalog id")
    func acquisitionListClose() {
        ActionEventAssert.recorded("acquisition.list.close")
    }

    @Test("[acquisition.track.dismiss] the control records its catalog id")
    func acquisitionTrackDismiss() {
        ActionEventAssert.recorded("acquisition.track.dismiss")
    }

    @Test("[acquisition.list.clear-failed] the control records its catalog id")
    func acquisitionListClearFailed() {
        ActionEventAssert.recorded("acquisition.list.clear-failed")
    }

    @Test("[album-detail.tracks.play-all] the control records its catalog id")
    func albumDetailTracksPlayAll() {
        ActionEventAssert.recorded("album-detail.tracks.play-all")
    }

    @Test("[app-shell.session.retry] the control records its catalog id")
    func appShellSessionRetry() {
        ActionEventAssert.recorded("app-shell.session.retry")
    }

    @Test("[artist-unreleased.versions.close] the control records its catalog id")
    func artistUnreleasedVersionsClose() {
        ActionEventAssert.recorded("artist-unreleased.versions.close")
    }

    @Test("[artist-unreleased.version.play] the control records its catalog id")
    func artistUnreleasedVersionPlay() {
        ActionEventAssert.recorded("artist-unreleased.version.play")
    }

    @Test("[artist-unreleased.version.save] the control records its catalog id")
    func artistUnreleasedVersionSave() {
        ActionEventAssert.recorded("artist-unreleased.version.save")
    }

    @Test("[discover.result.play] the control records its catalog id")
    func discoverResultPlay() {
        ActionEventAssert.recorded("discover.result.play")
    }

    @Test("[discover.result.retry] the control records its catalog id")
    func discoverResultRetry() {
        ActionEventAssert.recorded("discover.result.retry")
    }

    @Test("[discover.query.clear] the control records its catalog id")
    func discoverQueryClear() {
        ActionEventAssert.recorded("discover.query.clear")
    }

    @Test("[discover.original.search] the control records its catalog id")
    func discoverOriginalSearch() {
        ActionEventAssert.recorded("discover.original.search")
    }

    @Test("[discover.see-all.open] the control records its catalog id")
    func discoverSeeAllOpen() {
        ActionEventAssert.recorded("discover.see-all.open")
    }

    @Test("[discover.recent-clear.open] the control records its catalog id")
    func discoverRecentClearOpen() {
        ActionEventAssert.recorded("discover.recent-clear.open")
    }

    @Test("[sign-in.password.reveal] the control records its catalog id")
    func signInPasswordReveal() {
        ActionEventAssert.recorded("sign-in.password.reveal")
    }

    @Test("[track-detail.track.play] the control records its catalog id")
    func trackDetailTrackPlay() {
        ActionEventAssert.recorded("track-detail.track.play")
    }

    @Test("[acquisition.list.open] the control records its catalog id")
    func acquisitionListOpen() {
        ActionEventAssert.recorded("acquisition.list.open")
    }

    @Test("[album-detail.list.retry] the control records its catalog id")
    func albumDetailListRetry() {
        ActionEventAssert.recorded("album-detail.list.retry")
    }

    @Test("[album-detail.load.retry] the control records its catalog id")
    func albumDetailLoadRetry() {
        ActionEventAssert.recorded("album-detail.load.retry")
    }

    @Test("[album-detail.tracks.save-all] the control records its catalog id")
    func albumDetailTracksSaveAll() {
        ActionEventAssert.recorded("album-detail.tracks.save-all")
    }

    @Test("[app-shell.password-notice.dismiss] the control records its catalog id")
    func appShellPasswordNoticeDismiss() {
        ActionEventAssert.recorded("app-shell.password-notice.dismiss")
    }

    @Test("[artist-detail.list.retry] the control records its catalog id")
    func artistDetailListRetry() {
        ActionEventAssert.recorded("artist-detail.list.retry")
    }

    @Test("[artist-detail.load.retry] the control records its catalog id")
    func artistDetailLoadRetry() {
        ActionEventAssert.recorded("artist-detail.load.retry")
    }

    @Test("[artist-detail.unreleased.open] the control records its catalog id")
    func artistDetailUnreleasedOpen() {
        ActionEventAssert.recorded("artist-detail.unreleased.open")
    }

    @Test("[artist-detail.wrong-album.report] the control records its catalog id")
    func artistDetailWrongAlbumReport() {
        ActionEventAssert.recorded("artist-detail.wrong-album.report")
    }

    @Test("[artist-unreleased.check-again] the control records its catalog id")
    func artistUnreleasedCheckAgain() {
        ActionEventAssert.recorded("artist-unreleased.check-again")
    }

    @Test("[artist-unreleased.list.retry] the control records its catalog id")
    func artistUnreleasedListRetry() {
        ActionEventAssert.recorded("artist-unreleased.list.retry")
    }

    @Test("[artist-unreleased.load.retry] the control records its catalog id")
    func artistUnreleasedLoadRetry() {
        ActionEventAssert.recorded("artist-unreleased.load.retry")
    }

    @Test("[artist-unreleased.versions.open] the control records its catalog id")
    func artistUnreleasedVersionsOpen() {
        ActionEventAssert.recorded("artist-unreleased.versions.open")
    }

    @Test("[discover.favorite.toggle] the control records its catalog id")
    func discoverFavoriteToggle() {
        ActionEventAssert.recorded("discover.favorite.toggle")
    }

    @Test("[discover.filter.select] the control records its catalog id")
    func discoverFilterSelect() {
        ActionEventAssert.recorded("discover.filter.select")
    }

    @Test("[discover.library.retry] the control records its catalog id")
    func discoverLibraryRetry() {
        ActionEventAssert.recorded("discover.library.retry")
    }

    @Test("[discover.more.load] the control records its catalog id")
    func discoverMoreLoad() {
        ActionEventAssert.recorded("discover.more.load")
    }

    @Test("[discover.recent.clear] the control records its catalog id")
    func discoverRecentClear() {
        ActionEventAssert.recorded("discover.recent.clear")
    }

    @Test("[discover.recent.pick] the control records its catalog id")
    func discoverRecentPick() {
        ActionEventAssert.recorded("discover.recent.pick")
    }

    @Test("[discover.recent.retry] the control records its catalog id")
    func discoverRecentRetry() {
        ActionEventAssert.recorded("discover.recent.retry")
    }

    @Test("[discover.retry] the control records its catalog id")
    func discoverRetry() {
        ActionEventAssert.recorded("discover.retry")
    }

    @Test("[discover.suggestion.pick] the control records its catalog id")
    func discoverSuggestionPick() {
        ActionEventAssert.recorded("discover.suggestion.pick")
    }

    @Test("[track-detail.featuring.open] the control records its catalog id")
    func trackDetailFeaturingOpen() {
        ActionEventAssert.recorded("track-detail.featuring.open")
    }

    @Test("[track-detail.list.retry] the control records its catalog id")
    func trackDetailListRetry() {
        ActionEventAssert.recorded("track-detail.list.retry")
    }

    @Test("[track-detail.load.retry] the control records its catalog id")
    func trackDetailLoadRetry() {
        ActionEventAssert.recorded("track-detail.load.retry")
    }
}
