import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import Foundation
import Testing

private let utc = TimeZone(identifier: "UTC") ?? .gmt
private let march5 = Date(timeIntervalSince1970: 1_772_712_000)
private let march6 = Date(timeIntervalSince1970: 1_772_784_000)

@Suite(.timeLimit(.minutes(1)))
struct LibraryFormatTests {
    @Test("a length reads as minutes and seconds, rounded down, never negative")
    func duration() {
        #expect(LibraryFormat.duration(185) == "3:05")
        #expect(LibraryFormat.duration(215.9) == "3:35")
        #expect(LibraryFormat.duration(-1) == "0:00")
        #expect(LibraryFormat.duration(.infinity) == "0:00")
    }

    @Test("a stored size is in the largest unit that fits, to one decimal")
    func size() {
        #expect(LibraryFormat.size(512) == "512 byte")
        #expect(LibraryFormat.size(48_200) == "48.2 kB")
        #expect(LibraryFormat.size(4_250_000) == "4.3 MB")
        #expect(LibraryFormat.size(2_000_000) == "2 MB")
        #expect(LibraryFormat.size(2_300_000_000) == "2.3 GB")
        #expect(LibraryFormat.size(-5) == "0 byte")
    }

    @Test("a date reads as the day in the given zone")
    func day() {
        #expect(LibraryFormat.day(march5, in: utc) == "Mar 5, 2026")
        let pacific = TimeZone(identifier: "Pacific/Kiritimati") ?? .gmt
        #expect(LibraryFormat.day(march5, in: pacific) == "Mar 6, 2026")
    }
}

@Suite(.timeLimit(.minutes(1)))
struct TrackDetailRowsTests {
    private func pairs(_ rows: [DetailRow]) -> [String] {
        rows.map { "\($0.label): \($0.value)" }
    }

    @Test("a song lists its album and the day it was added")
    func trackRows() {
        let track = LibraryEntry(
            id: "t", title: "Song", artist: "Ada", album: "Dawn", addedAt: march5)
        #expect(
            pairs(TrackDetails.rows(for: track, in: utc)) == [
                "Album: Dawn", "Added to your library: Mar 5, 2026",
            ])
        #expect(TrackDetails.rows(for: LibraryEntry(id: "t", title: "S", artist: "A")).isEmpty)
    }

    @Test(
        "the file facts list the download day, measured against expected length, codec, bitrate and size"
    )
    func allFacts() {
        let facts = TrackFacts(
            completedAt: march6, measuredSeconds: 214.6, targetSeconds: 215, codec: "opus",
            kbps: 160, storedBytes: 4_250_000)
        #expect(
            pairs(TrackDetails.rows(for: facts, in: utc)) == [
                "Downloaded: Mar 6, 2026", "Length: 3:34 (expected 3:35)", "Codec: opus",
                "Bitrate: 160 kbps", "File size: 4.3 MB",
            ])
    }

    @Test("a fact the server did not send has no row, and one length shows alone")
    func partialFacts() {
        let only = TrackFacts(completedAt: march6, measuredSeconds: 61)
        #expect(
            pairs(TrackDetails.rows(for: only, in: utc)) == [
                "Downloaded: Mar 6, 2026", "Length: 1:01",
            ])
        let target = TrackFacts(completedAt: march6, targetSeconds: 90, codec: "")
        #expect(
            pairs(TrackDetails.rows(for: target, in: utc)) == [
                "Downloaded: Mar 6, 2026", "Length: 1:30",
            ])
    }
}

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct TrackDetailsModelTests {
    private let rig = Rig()
    private let track = LibraryEntry(
        id: "t1", title: "Song", artist: "Ada", album: "Dawn", addedAt: march5)

    @Test("[library-browse.track-details.open] the sheet shows row details, then file facts")
    func loadsFacts() async {
        await rig.library.onFacts { _ in
            .success(TrackFacts(completedAt: march6, codec: "opus", kbps: 160))
        }
        let model = rig.feature.makeTrackActions().details(of: track, in: utc)

        #expect(model.title == "Song \u{2014} Ada")
        #expect(model.rows.map(\.value) == ["Dawn", "Mar 5, 2026"])
        #expect(model.facts == .loading)
        await model.load()

        guard case .loaded(let rows) = model.facts else {
            Issue.record("expected loaded facts, got \(model.facts)")
            return
        }
        #expect(rows.map(\.value) == ["Mar 6, 2026", "opus", "160 kbps"])
        #expect(await rig.library.log.calls == [.facts("t1")])
    }

    @Test("a song with no recorded file facts says so")
    func none() async {
        let model = rig.feature.makeTrackActions().details(of: track, in: utc)
        await model.load()
        #expect(model.facts == .none)
    }

    @Test("[library-browse.track-details.retry] a failed load says why, and retry loads again")
    func failureThenRetry() async {
        await rig.library.onFacts { _ in .failure(.offline) }
        let model = rig.feature.makeTrackActions().details(of: track, in: utc)
        await model.load()
        guard case .failed(let text) = model.facts else {
            Issue.record("expected a failure, got \(model.facts)")
            return
        }
        #expect(text.hasPrefix("Couldn't load the file details."))
        #expect(text.hasSuffix("Try again."))

        await rig.library.onFacts { _ in .success(TrackFacts(completedAt: march6)) }
        await model.load()
        #expect(
            model.facts
                == .loaded([DetailRow(id: "downloaded", label: "Downloaded", value: "Mar 6, 2026")])
        )
    }

    @Test("a call that is left keeps what the sheet showed before")
    func cancelledKeepsPrevious() async {
        await rig.library.onFacts { _ in .failure(.offline) }
        let model = rig.feature.makeTrackActions().details(of: track, in: utc)
        await model.load()
        let failed = model.facts
        await rig.library.onFacts { _ in .failure(.cancelled) }
        await model.load()
        #expect(model.facts == failed)
    }

    @Test("a call that is left shows nothing")
    func cancelled() async {
        await rig.library.onFacts { _ in .failure(.cancelled) }
        let model = rig.feature.makeTrackActions().details(of: track, in: utc)
        await model.load()
        #expect(model.facts == .loading)
    }
}

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct PlaylistDatesTests {
    private let rig = Rig()

    @Test("a playlist card says when it was last updated, and only that")
    func cardLine() {
        let playlist = Playlist(
            id: "p", name: "Mix", trackCount: 2, createdAt: march5, updatedAt: march6)
        #expect(LibraryDisplay.line(playlist, in: utc) == "2 songs \u{00B7} Updated Mar 6, 2026")
        #expect(LibraryDisplay.line(Fixture.playlist("p")) == "2 songs")
    }

    @Test("a playlist's header says when it was created and updated")
    func headerDates() {
        let playlist = Playlist(
            id: "p", name: "Mix", trackCount: 2, createdAt: march5, updatedAt: march6)
        #expect(
            LibraryDisplay.dates(playlist, in: utc)
                == "Created Mar 5, 2026 \u{00B7} Updated Mar 6, 2026")
        #expect(LibraryDisplay.dates(Fixture.playlist("p")) == nil)
    }

    @Test("removing a song says how many the server removed, from the playlist's name")
    func removalToast() async {
        await rig.playlists.onDetail { _ in
            .success(
                PlaylistDetail(
                    playlist: Fixture.playlist("p", name: "Road"), totalDurationSeconds: 0,
                    tracks: Fixture.tracks(1...2)))
        }
        await rig.playlists.onRemove { _, _ in .success(1) }
        let model = rig.feature.makePlaylistDetail(
            id: "p", playlists: rig.feature.makePlaylistsModel())
        await model.load()

        let one = await model.remove(Fixture.track("t1"))
        #expect(one == .done("Removed 1 song from Road."))

        await rig.playlists.onRemove { _, _ in .success(0) }
        #expect(await model.remove(Fixture.track("t1")) == .done("Removed 0 songs from Road."))
    }

    @Test("a failed removal has no toast")
    func removalFails() async {
        await rig.playlists.onDetail { _ in
            .success(
                PlaylistDetail(
                    playlist: Fixture.playlist("p"), totalDurationSeconds: 0, tracks: []))
        }
        await rig.playlists.onRemove { _, _ in .failure(.offline) }
        let model = rig.feature.makePlaylistDetail(
            id: "p", playlists: rig.feature.makePlaylistsModel())
        await model.load()

        let outcome = await model.remove(Fixture.track("t1"))
        #expect(outcome.failureText != nil)
        if case .done = outcome { Issue.record("a failed removal must not be done") }
    }
}

@Suite(.timeLimit(.minutes(1)))
struct TrackLinkTests {
    @Test(
        "a song links to its album and artist by the keys the server sent, with the album artist as subtitle"
    )
    func links() {
        let track = LibraryEntry(
            id: "t", title: "S", artist: "Ada", album: "Dawn", albumArtist: "Various Artists",
            albumIdentityKey: "alb/1", artistIdentityKey: "art 1")
        #expect(
            track.albumLink
                == GroupLink(identityKey: "alb/1", title: "Dawn", subtitle: "Various Artists"))
        #expect(track.artistLink == GroupLink(identityKey: "art 1", title: "Ada", subtitle: nil))
    }

    @Test("the album link carries the row's artwork, and the page you are on is not offered again")
    func scopeAndArtwork() {
        let art = URL(string: "https://img.altune.test/a.jpg")
        let track = LibraryEntry(
            id: "t", title: "S", artist: "Ada", album: "Dawn", artworkURL: art,
            albumIdentityKey: "alb", artistIdentityKey: "art")
        #expect(track.albumLink?.artworkURL == art)
        #expect(track.albumLink(outside: .all)?.identityKey == "alb")
        #expect(track.artistLink(outside: .all)?.identityKey == "art")
        #expect(track.albumLink(outside: .album(identityKey: "alb")) == nil)
        #expect(track.artistLink(outside: .album(identityKey: "alb"))?.identityKey == "art")
        #expect(track.artistLink(outside: .artist(identityKey: "art")) == nil)
        #expect(track.albumLink(outside: .artist(identityKey: "art"))?.identityKey == "alb")
    }

    @Test("no key, an empty key or no album name means no link")
    func noLinks() {
        let bare = LibraryEntry(id: "t", title: "S", artist: "Ada", album: "Dawn")
        #expect(bare.albumLink == nil)
        #expect(bare.artistLink == nil)
        let empty = LibraryEntry(
            id: "t", title: "S", artist: "Ada", album: "Dawn", albumIdentityKey: "",
            artistIdentityKey: "")
        #expect(empty.albumLink == nil)
        #expect(empty.artistLink == nil)
        let unnamed = LibraryEntry(id: "t", title: "S", artist: "Ada", albumIdentityKey: "alb")
        #expect(unnamed.albumLink == nil)
    }
}
