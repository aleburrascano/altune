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

    @Test("a control with no event of its own sends action_performed named by its catalog id")
    func namedByCatalogID() {
        for (tag, action) in Self.recorded {
            let id = String(tag.dropFirst().dropLast())
            let event = ClientEvent.buildActionPerformed(action: action)
            #expect(event.type == .actionPerformed, Comment(rawValue: tag))
            #expect(event.payload == ["action": .string(id)], Comment(rawValue: tag))
        }
    }

    @Test("[queue.clear] [queue.clear-all] the queue clear controls send action_performed by catalog id")
    func queueClearControls() {
        let pairs: [(String, ActionName)] = [
            ("queue.clear", .queueClear), ("queue.clear-all", .queueClearAll),
        ]
        for (id, action) in pairs {
            let event = ClientEvent.buildActionPerformed(action: action)
            #expect(event.type == .actionPerformed, Comment(rawValue: id))
            #expect(event.payload == ["action": .string(id)], Comment(rawValue: id))
        }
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
