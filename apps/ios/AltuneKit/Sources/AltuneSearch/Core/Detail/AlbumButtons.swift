import AltuneStrings

public struct AlbumButtons: Equatable, Sendable {
    public let playTitle: String
    public let canPlay: Bool
    public let saveToPlayNote: String?
    public let saveAllTitle: String?
    public let saveAllLabel: String
    public let canSaveAll: Bool

    package init(playable: Int, unsaved: Int, isSaving: Bool) {
        canPlay = playable > 0
        playTitle =
            canPlay
            ? Strings.Search.Album.PlayAll.action(count: playable)
            : Strings.Library.Track.Play.action
        saveToPlayNote = canPlay ? nil : Strings.Search.Album.SaveToPlay.body
        saveAllTitle =
            unsaved == 0
            ? nil
            : isSaving
                ? Strings.Search.Save.Saving.status
                : Strings.Search.Album.SaveAll.action(count: unsaved)
        saveAllLabel = Strings.Search.Album.SaveAll.label(count: unsaved)
        canSaveAll = !isSaving
    }
}
