import Testing

@Suite(.timeLimit(.minutes(1)))
struct PlaybackActionEventsTests {
    @Test("[queue.clear] the control records its catalog id")
    func queueClear() {
        ActionEventAssert.recorded("queue.clear")
    }

    @Test("[queue.clear-all] the control records its catalog id")
    func queueClearAll() {
        ActionEventAssert.recorded("queue.clear-all")
    }

    @Test("[player-ui.lyrics.back] the control records its catalog id")
    func playerUiLyricsBack() {
        ActionEventAssert.recorded("player-ui.lyrics.back")
    }

    @Test("[player-ui.lyrics.open] the control records its catalog id")
    func playerUiLyricsOpen() {
        ActionEventAssert.recorded("player-ui.lyrics.open")
    }

    @Test("[player-ui.lyrics.retry] the control records its catalog id")
    func playerUiLyricsRetry() {
        ActionEventAssert.recorded("player-ui.lyrics.retry")
    }

    @Test("[player-ui.lyrics.seek-line] the control records its catalog id")
    func playerUiLyricsSeekLine() {
        ActionEventAssert.recorded("player-ui.lyrics.seek-line")
    }

    @Test("[player-ui.options.open] the control records its catalog id")
    func playerUiOptionsOpen() {
        ActionEventAssert.recorded("player-ui.options.open")
    }

    @Test("[player-ui.playback.retry] the control records its catalog id")
    func playerUiPlaybackRetry() {
        ActionEventAssert.recorded("player-ui.playback.retry")
    }

    @Test("[player-ui.player.close] the control records its catalog id")
    func playerUiPlayerClose() {
        ActionEventAssert.recorded("player-ui.player.close")
    }

    @Test("[player-ui.player.open] the control records its catalog id")
    func playerUiPlayerOpen() {
        ActionEventAssert.recorded("player-ui.player.open")
    }

    @Test("[player-ui.queue.open] the control records its catalog id")
    func playerUiQueueOpen() {
        ActionEventAssert.recorded("player-ui.queue.open")
    }

    @Test("[player-ui.source.open] the control records its catalog id")
    func playerUiSourceOpen() {
        ActionEventAssert.recorded("player-ui.source.open")
    }

    @Test("[player-ui.repeat.cycle] the control records its catalog id")
    func playerUiRepeatCycle() {
        ActionEventAssert.recorded("player-ui.repeat.cycle")
    }

    @Test("[player-ui.seek.set] the control records its catalog id")
    func playerUiSeekSet() {
        ActionEventAssert.recorded("player-ui.seek.set")
    }

    @Test("[player-ui.shuffle.toggle] the control records its catalog id")
    func playerUiShuffleToggle() {
        ActionEventAssert.recorded("player-ui.shuffle.toggle")
    }

    @Test("[player-ui.transport.next] the control records its catalog id")
    func playerUiTransportNext() {
        ActionEventAssert.recorded("player-ui.transport.next")
    }

    @Test("[player-ui.transport.previous] the control records its catalog id")
    func playerUiTransportPrevious() {
        ActionEventAssert.recorded("player-ui.transport.previous")
    }

    @Test("[player-ui.transport.toggle] the control records its catalog id")
    func playerUiTransportToggle() {
        ActionEventAssert.recorded("player-ui.transport.toggle")
    }

    @Test("[queue.item.earlier] the control records its catalog id")
    func queueItemEarlier() {
        ActionEventAssert.recorded("queue.item.earlier")
    }

    @Test("[queue.item.later] the control records its catalog id")
    func queueItemLater() {
        ActionEventAssert.recorded("queue.item.later")
    }

    @Test("[queue.item.play] the control records its catalog id")
    func queueItemPlay() {
        ActionEventAssert.recorded("queue.item.play")
    }

    @Test("[queue.item.remove] the control records its catalog id")
    func queueItemRemove() {
        ActionEventAssert.recorded("queue.item.remove")
    }

    @Test("[queue.sheet.close] the control records its catalog id")
    func queueSheetClose() {
        ActionEventAssert.recorded("queue.sheet.close")
    }

    @Test("[rate-sleep-volume.rate.set] the control records its catalog id")
    func rateSleepVolumeRateSet() {
        ActionEventAssert.recorded("rate-sleep-volume.rate.set")
    }

    @Test("[rate-sleep-volume.sheet.close] the control records its catalog id")
    func rateSleepVolumeSheetClose() {
        ActionEventAssert.recorded("rate-sleep-volume.sheet.close")
    }

    @Test("[rate-sleep-volume.sleep.set] the control records its catalog id")
    func rateSleepVolumeSleepSet() {
        ActionEventAssert.recorded("rate-sleep-volume.sleep.set")
    }

    @Test("[rate-sleep-volume.volume.set] the control records its catalog id")
    func rateSleepVolumeVolumeSet() {
        ActionEventAssert.recorded("rate-sleep-volume.volume.set")
    }
}
