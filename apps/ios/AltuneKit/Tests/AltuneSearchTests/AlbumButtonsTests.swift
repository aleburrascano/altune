import AltuneSearch
import AltuneStrings
import Testing

@Suite(
    "The album buttons say what they do, and offer only what can be done", .timeLimit(.minutes(1)))
struct AlbumButtonsTests {
    @Test("an album with playable tracks plays them all, one without says to save first")
    func play() {
        let some = AlbumButtons(playable: 3, unsaved: 0, isSaving: false)
        let none = AlbumButtons(playable: 0, unsaved: 2, isSaving: false)

        #expect(some.canPlay)
        #expect(some.playTitle == Strings.Search.Album.PlayAll.action(count: 3))
        #expect(some.saveToPlayNote == nil)
        #expect(!none.canPlay)
        #expect(none.playTitle == Strings.Library.Track.Play.action)
        #expect(none.saveToPlayNote == Strings.Search.Album.SaveToPlay.body)
    }

    @Test("save all shows only with unsaved tracks, and says saving while it runs")
    func saveAll() {
        let idle = AlbumButtons(playable: 0, unsaved: 2, isSaving: false)
        let saving = AlbumButtons(playable: 0, unsaved: 2, isSaving: true)

        #expect(AlbumButtons(playable: 1, unsaved: 0, isSaving: false).saveAllTitle == nil)
        #expect(idle.saveAllTitle == Strings.Search.Album.SaveAll.action(count: 2))
        #expect(idle.saveAllLabel == Strings.Search.Album.SaveAll.label(count: 2))
        #expect(idle.canSaveAll)
        #expect(saving.saveAllTitle == Strings.Search.Save.Saving.status)
        #expect(!saving.canSaveAll)
    }
}
