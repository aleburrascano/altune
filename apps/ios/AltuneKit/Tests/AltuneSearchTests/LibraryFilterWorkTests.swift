import AltuneSearch
import AltuneShared
import Testing

@Suite("A library read is reported as its own work about its own key", .timeLimit(.minutes(1)))
struct LibraryFilterWorkTests {
    @Test("an album's and an artist's library reads are told apart")
    func work() {
        let album = LibraryFilter.album(identityKey: IdentityKey("al"))
        let artist = LibraryFilter.artist(identityKey: IdentityKey("ar"))

        #expect(album.refreshWork == .refreshAlbumLibrary)
        #expect(artist.refreshWork == .refreshArtistLibrary)
        #expect(album.subject == .identity(IdentityKey("al")))
        #expect(artist.subject == .identity(IdentityKey("ar")))
    }
}
