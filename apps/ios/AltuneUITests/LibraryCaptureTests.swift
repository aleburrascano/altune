import XCTest

@MainActor
final class LibraryCaptureTests: CaptureTestCase {
    func testCapturesTheLibraryTabsAndTheSelectionBar() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)
            openTab("Library", in: app, appearance: appearance)

            wait(for: "playlist-Road Trip", in: app, appearance: appearance)
            capture("library-playlists", appearance: appearance)

            tap("library-chip-Tracks", in: app, appearance: appearance)
            wait(for: "track-Get Lucky", in: app, appearance: appearance)
            capture("library-tracks", appearance: appearance)

            tap("library-chip-Albums", in: app, appearance: appearance)
            wait(for: "album-Discovery", in: app, appearance: appearance)
            capture("library-albums", appearance: appearance)

            tap("library-chip-Artists", in: app, appearance: appearance)
            wait(for: "artist-Daft Punk", in: app, appearance: appearance)
            capture("library-artists", appearance: appearance)

            tap("library-chip-Tracks", in: app, appearance: appearance)
            tap("track-menu-Get Lucky", in: app, appearance: appearance)
            app.buttons["Select"].firstMatch.tap()
            wait(for: "selected-count", in: app, appearance: appearance)
            capture("library-selection", appearance: appearance)

            tap("selection-delete", in: app, appearance: appearance)
            expect(app.buttons["Delete 1 track"], "the delete confirmation", appearance)
            capture("library-delete-confirm", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesAPlaylistAndItsAddTracksSheet() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)
            openTab("Library", in: app, appearance: appearance)

            tap("playlist-Road Trip", in: app, appearance: appearance)
            wait(for: "playlist-add-tracks", in: app, appearance: appearance)
            capture("library-playlist", appearance: appearance)

            tap("playlist-add-tracks", in: app, appearance: appearance)
            wait(for: "add-tracks-submit", in: app, appearance: appearance)
            capture("library-add-tracks", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesTheAddToPlaylistSheetAndTheNameSheet() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)
            openTab("Library", in: app, appearance: appearance)
            tap("library-chip-Tracks", in: app, appearance: appearance)

            tap("track-menu-Get Lucky", in: app, appearance: appearance)
            app.buttons["Add to playlist"].firstMatch.tap()
            wait(for: "add-to-Road Trip", in: app, appearance: appearance)
            capture("library-add-to-playlist", appearance: appearance)

            tap("add-new-playlist", in: app, appearance: appearance)
            wait(for: "playlist-name-field", in: app, appearance: appearance)
            capture("library-new-playlist", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesAnAlbumPage() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)
            openTab("Library", in: app, appearance: appearance)
            tap("library-chip-Albums", in: app, appearance: appearance)

            tap("album-Discovery", in: app, appearance: appearance)
            wait(for: "play-all", in: app, appearance: appearance)
            wait(for: "track-One More Time", in: app, appearance: appearance)
            capture("library-album", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesTheFeaturingPageOpenedFromATrackPage() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)

            tap("recent-daft punk", in: app, appearance: appearance)
            tap("hit-track-Get Lucky", in: app, appearance: appearance, scrollingIfNeeded: true)
            tap(
                "featuring-Pharrell Williams", in: app, appearance: appearance,
                scrollingIfNeeded: true)
            wait(for: "track-Get Lucky", in: app, appearance: appearance)
            capture("featuring", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesSettingsAndItsActions() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)
            openTab("Settings", in: app, appearance: appearance)
            wait(for: "settings-theme", in: app, appearance: appearance)
            wait(for: "settings-backfill", in: app, appearance: appearance)
            wait(for: "app-version", in: app, appearance: appearance)
            capture("settings", appearance: appearance)

            tap("settings-backfill", in: app, appearance: appearance)
            let summary = app.buttons.matching(
                NSPredicate(format: "label CONTAINS %@", "Updated 2 of 5 tracks.")
            ).firstMatch
            expect(summary, "the backfill summary", appearance)
            capture("settings-backfill-done", appearance: appearance)

            tap("settings-clear-history", in: app, appearance: appearance)
            expect(app.buttons["Clear history"], "the clear confirmation", appearance)
            capture("settings-clear-confirm", appearance: appearance)
            app.terminate()
        }
    }
}
