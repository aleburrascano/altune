import AltuneLibrary
import AltuneShared
import Testing

@Suite(.timeLimit(.minutes(1)))
struct CoreTests {
    @Test("each tab offers the sorts the server has for it, and a default that is one of them")
    func sorts() {
        #expect(LibraryChip.playlists.sortOptions == [.recent, .alphabetical])
        #expect(LibraryChip.artists.sortOptions == [.recent, .alphabetical])
        #expect(LibraryChip.tracks.sortOptions == [.recent, .alphabetical, .year])
        #expect(LibraryChip.albums.sortOptions == [.recent, .alphabetical, .year])
        for chip in LibraryChip.allCases {
            #expect(chip.sortOptions.contains(chip.defaultSort))
        }
        #expect(LibraryChip.albums.defaultSort == .alphabetical)
        #expect(LibraryChip.tracks.defaultSort == .recent)
    }

    @Test("a search shorter than two letters is not sent, and a long one is cut")
    func searchable() {
        #expect(LibraryText.searchable(" a ") == "")
        #expect(LibraryText.searchable("  ab ") == "ab")
        #expect(LibraryText.searchable(String(repeating: "x", count: 150)).count == 100)
    }

    @Test("a playlist name is trimmed, must not be empty or long, and must differ from the old one")
    func names() {
        #expect(PlaylistRules.checkName("  Road  ") == .valid("Road"))
        #expect(PlaylistRules.checkName("   ") == .problem("Give the playlist a name."))
        #expect(PlaylistRules.checkName(String(repeating: "x", count: 100)).isValid)
        #expect(!PlaylistRules.checkName(String(repeating: "x", count: 101)).isValid)
        #expect(
            PlaylistRules.checkName("Road", current: "Road")
                == .problem("That is already its name."))
    }

    @Test("a playlist name is counted in UTF-8 bytes, as the server counts it")
    func nameBytes() {
        let fiftyAccented = String(repeating: "\u{00E9}", count: 50)
        let fiftyOneAccented = String(repeating: "\u{00E9}", count: 51)
        #expect(fiftyAccented.utf8.count == 100)
        #expect(PlaylistRules.checkName(fiftyAccented).isValid)
        #expect(!PlaylistRules.checkName(fiftyOneAccented).isValid)
        #expect(PlaylistRules.checkName(String(repeating: "\u{1F3B5}", count: 25)).isValid)
        #expect(!PlaylistRules.checkName(String(repeating: "\u{1F3B5}", count: 26)).isValid)
        #expect(!PlaylistRules.checkName(String(repeating: "\u{65E5}", count: 34)).isValid)
        #expect(
            PlaylistRules.checkName(fiftyOneAccented)
                == .problem(
                    "Use up to 100 letters. "
                        + "Accented, non-Latin and emoji characters count as 2 to 4 each."))
    }

    @Test("what an add did is said in words")
    func addedText() {
        func text(_ added: Int, _ skipped: Int) -> String {
            let outcome = AddOutcome(added: added, skipped: skipped)
            return PlaylistRules.addedText(outcome, playlistName: "Road")
        }
        #expect(text(1, 0) == "Added to Road.")
        #expect(text(3, 2) == "Added 3 tracks to Road. 2 already there.")
        #expect(text(0, 1) == "Already in Road.")
        #expect(text(0, 4) == "All 4 tracks were already in Road.")
    }

    @Test("a new playlist says when its tracks could not be added")
    func createdText() {
        let playlist = Playlist(id: "p", name: "Road", trackCount: 0)
        #expect(
            CreatedPlaylist(playlist: playlist, outcome: nil, addFailed: false).text
                == "Created Road.")
        #expect(
            CreatedPlaylist(playlist: playlist, outcome: nil, addFailed: true).text
                == "Created Road, but the tracks could not be added. Add them from the playlist.")
        #expect(
            CreatedPlaylist(
                playlist: playlist, outcome: AddOutcome(added: 1, skipped: 0), addFailed: false
            ).text == "Created Road. Added to Road.")
    }

    @Test("rows read as the web and Expo rows do")
    func lines() {
        #expect(LibraryDisplay.line(Fixture.track("1")) == "Artist")
        let withAlbum = LibraryEntry(id: "1", title: "T", artist: "Artist", album: "Disc")
        #expect(LibraryDisplay.line(withAlbum) == "Artist \u{00B7} Disc")
        let album = AlbumGroup(
            key: "k", identityKey: "i", album: "Disc", artist: "Artist", year: 2001, trackCount: 1)
        #expect(LibraryDisplay.line(album) == "Artist \u{00B7} 2001 \u{00B7} 1 track")
        #expect(LibraryDisplay.summary(trackCount: 2, totalDurationSeconds: 20) == "2 tracks")
        #expect(
            LibraryDisplay.summary(trackCount: 2, totalDurationSeconds: 600)
                == "2 tracks \u{00B7} 10 min")
        #expect(AcquisitionStatus.pending.text == "Downloading\u{2026}")
        #expect(AcquisitionStatus.failed.text == "Download failed")
        #expect(AcquisitionStatus.ready.text == "In library")
    }

    @Test("a link with no name and no id cannot be asked about")
    func featuredIdentity() {
        #expect(!FeaturedArtist(name: "").isIdentified)
        #expect(FeaturedArtist(name: "", mbid: "m").isIdentified)
        #expect(FeaturedArtist(name: "", deezerID: 4).isIdentified)
        #expect(FeaturedArtist(name: "Ann").isIdentified)
    }

    @Test("the bulk delete message counts what is left and stays quiet when all went")
    func bulkMessage() {
        let allGone = BulkDeleteResult(
            requested: 2, deletedIDs: ["a", "b"], failures: [:], cancelled: false)
        #expect(LibraryDisplay.bulkDeleteFailure(allGone) == nil)
        let part = BulkDeleteResult(
            requested: 3, deletedIDs: ["a"],
            failures: ["b": .offline, "c": .refused(.unauthorized)], cancelled: false)
        #expect(part.dominantFailure == .refused(.unauthorized))
        #expect(
            LibraryDisplay.bulkDeleteFailure(part)
                == "2 of 3 tracks could not be removed. Your session has ended. Sign in again. Try again."
        )
        let stopped = BulkDeleteResult(
            requested: 3, deletedIDs: [], failures: [:], cancelled: true)
        #expect(LibraryDisplay.bulkDeleteFailure(stopped) == nil)
    }
}
