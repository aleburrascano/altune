import AltuneOffline
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OfflineCopyTests {
    @Test("each pin state shows the glyph and menu item the Expo app shows")
    func statusDisplay() {
        let never = SavedStatusDisplay.of(nil)
        #expect(never.glyph == nil)
        #expect(never.menuLabel == "Save offline")
        #expect(never.menuAction == .save)

        let ready = SavedStatusDisplay.of(.ready)
        #expect(ready.glyph == .downloaded)
        #expect(ready.menuLabel == "Remove from offline")
        #expect(ready.menuAction == .remove)

        for waiting in [PinStatus.queued, .downloading] {
            let display = SavedStatusDisplay.of(waiting)
            #expect(display.glyph == .downloading)
            #expect(display.menuLabel == "Cancel saving offline")
            #expect(display.menuAction == .remove)
        }

        let failed = SavedStatusDisplay.of(.failed)
        #expect(failed.glyph == .failed)
        #expect(failed.menuLabel == "Retry download")
        #expect(failed.menuAction == .save)
    }

    @Test("the glyphs are named for a screen reader")
    func glyphLabels() {
        #expect(SavedGlyph.downloaded.label == "Saved offline")
        #expect(SavedGlyph.downloading.label == "Saving offline")
        #expect(SavedGlyph.failed.label == "Couldn't save offline")
    }

    @Test("a group with nothing ready says there is nothing to download")
    func nothingToDownload() {
        let none = OfflineEligibility(readyIDs: []) { _ in nil }
        #expect(none.groupAction == .nothing)
        #expect(none.groupAction.label == "Nothing to save offline yet")
        #expect(!none.allSaved)
    }

    @Test("a group offers all, then the rest, then removal as its tracks are saved")
    func groupLabels() {
        let ids = ["a", "b", "c"]
        let fresh = OfflineEligibility(readyIDs: ids) { _ in nil }
        #expect(fresh.groupAction.label == "Save all offline (3)")
        #expect(fresh.selectionLabel == "Save offline")

        let partial = OfflineEligibility(readyIDs: ids) { $0 == "a" ? .ready : .queued }
        #expect(partial.groupAction.label == "Save rest offline (2)")
        #expect(partial.savedCount == 1)
        #expect(partial.selectionLabel == "Save offline")

        let saved = OfflineEligibility(readyIDs: ids) { _ in .ready }
        #expect(saved.groupAction == .removeAll)
        #expect(saved.groupAction.label == "Remove all from offline")
        #expect(saved.selectionLabel == "Remove from offline")
    }

    @Test("a failed save still counts as remaining")
    func failedRemains() {
        let group = OfflineEligibility(readyIDs: ["a", "b"]) { $0 == "a" ? .ready : .failed }
        #expect(group.remaining == 1)
        #expect(group.groupAction.label == "Save rest offline (1)")
    }

    @Test("sizes read as the Expo app reads them")
    func byteSizes() {
        #expect(ByteSize.label(0) == "0 B")
        #expect(ByteSize.label(1_023) == "1023 B")
        #expect(ByteSize.label(1_024) == "1.0 KB")
        #expect(ByteSize.label(1_536) == "1.5 KB")
        #expect(ByteSize.label(10 * 1_024) == "10 KB")
        #expect(ByteSize.label(5_242_880) == "5.0 MB")
        #expect(ByteSize.label(250 * 1_048_576) == "250 MB")
        #expect(ByteSize.label(3 * 1_073_741_824) == "3.0 GB")
        #expect(ByteSize.label(2_048 * 1_073_741_824) == "2048 GB")
    }

    @Test("the downloads row says what is on the device")
    func usageRow() {
        let none = DownloadStats(readyCount: 0, bytes: 0)
        #expect(none.usage == .none)
        #expect(none.usageLabel == "Nothing saved offline on this device")
        #expect(none.usageDetail == nil)

        let leftover = DownloadStats(readyCount: 0, bytes: 2_048)
        #expect(leftover.usage == .leftover)
        #expect(leftover.usageLabel == "Leftover offline files")
        #expect(leftover.usageDetail == "2.0 KB")

        let one = DownloadStats(readyCount: 1, bytes: 5_242_880)
        #expect(one.usage == .tracks)
        #expect(one.usageLabel == "1 song")
        #expect(one.usageDetail == "5.0 MB")
        #expect(DownloadStats(readyCount: 12, bytes: 1).usageLabel == "12 songs")
    }

    @Test("removing all says what goes and what stays")
    func removeCopy() {
        let tracks = DownloadStats(readyCount: 3, bytes: 5_242_880)
        #expect(tracks.removeDetail == "Frees 5.0 MB \u{00B7} songs stay in your library")
        let stays = "They stay in your library and can be saved offline again."
        let deleted = "3 songs (5.0 MB) will be deleted from this device."
        #expect(tracks.removeConfirmBody == "\(deleted) \(stays)")
        let single = DownloadStats(readyCount: 1, bytes: 5_242_880)
        let alone = "It stays in your library and can be saved offline again."
        #expect(
            single.removeConfirmBody
                == "1 song (5.0 MB) will be deleted from this device. \(alone)")
        let leftover = DownloadStats(readyCount: 0, bytes: 2_048)
        #expect(
            leftover.removeConfirmBody
                == "Leftover offline files (2.0 KB) will be deleted from this device.")
        #expect(
            DownloadStats.partialRemovalMessage
                == "Some songs couldn't be removed from offline \u{2014} try again.")
    }

    @Test("a full store, a failed save and a failed removal are each told in the Expo words")
    func alerts() {
        #expect(OfflineAlert.refusal(.storageFull, requested: 4) == .storageFull)
        #expect(OfflineAlert.storageFull.title == "Not enough storage")
        let paused = "Saving offline is paused because storage is full."
        #expect(
            OfflineAlert.storageFull.message
                == "\(paused) Remove some songs from offline or free up space, then try again."
        )
        #expect(OfflineAlert.refusal(nil, requested: 4) == nil)
        #expect(OfflineAlert.refusal(.accepted, requested: 4) == nil)
        let refused = OfflineAlert.refusal(.notSignedIn, requested: 4)
        #expect(refused?.title == "Some songs couldn't be saved offline")
        #expect(
            refused?.message
                == "4 of 4 songs couldn't be saved offline. Retry them from each song's menu.")
        let remain = OfflineAlert.removeFailed(requested: 5, failed: 2)
        #expect(remain?.title == "Some songs are still saved offline")
        #expect(
            remain?.message
                == "2 of 5 songs could not be removed from offline. Try removing them again.")
        #expect(OfflineAlert.removeFailed(requested: 5, failed: 0) == nil)
    }
}
