import AltuneStrings
import Foundation

public struct ResultRowValue: Equatable, Sendable, Identifiable {
    public struct Play: Equatable, Sendable {
        public let text: String
        public let label: String
    }

    public struct Save: Equatable, Sendable {
        public let text: String
        public let label: String
        public let isEnabled: Bool
        public let state: SaveState
        public let explanation: String
    }

    public struct Favorite: Equatable, Sendable {
        public let text: String
        public let label: String
        public let isOn: Bool
        public let isEnabled: Bool
        public let isWorking: Bool
    }

    public let id: RowID
    public let hit: Hit
    public let title: String
    public let line: String
    public let imageURL: URL?
    public let isRound: Bool
    public let libraryNote: String?
    public let detail: DetailTarget?
    public let play: Play?
    public let save: Save?
    public let favorite: Favorite
    public let error: String?
}

package struct RowMarks: Equatable, Sendable {
    package var saveState: SaveState = .add
    package var favorite = FavoriteMark(isOn: false, isBusy: false)
    package var detail: DetailTarget?
    package var error: String?
}

package struct FavoriteMark: Equatable, Sendable {
    let isOn: Bool
    let isBusy: Bool

    package init(isOn: Bool, isBusy: Bool) {
        self.isOn = isOn
        self.isBusy = isBusy
    }
}

extension ResultRowValue {
    package init(hit: Hit, at index: Int, _ mark: (inout RowMarks) -> Void) {
        var marks = RowMarks()
        mark(&marks)
        let saveState = marks.saveState
        let favorite = marks.favorite
        let owned = hit.playableTrack != nil
        self.init(
            id: hit.listID(at: index),
            hit: hit,
            title: hit.title,
            line: hit.lineWithDuration,
            imageURL: hit.imageURL,
            isRound: hit.kind == .artist,
            libraryNote: hit.libraryCountText,
            detail: marks.detail,
            play: hit.canPlay
                ? ResultRowValue.Play(
                    text: owned
                        ? Strings.Library.Track.Play.action : Strings.Search.Hit.Preview.action,
                    label: owned
                        ? Strings.Library.Track.Play.label(title: hit.title)
                        : Strings.Search.Hit.Preview.label(title: hit.title))
                : nil,
            save: hit.kind == .track
                ? ResultRowValue.Save(
                    text: saveState.text,
                    label: saveState.label(for: hit.title),
                    isEnabled: saveState.isActionable,
                    state: saveState,
                    explanation: saveState.explanation)
                : nil,
            favorite: ResultRowValue.Favorite(
                text: favorite.isOn
                    ? Strings.Search.Favorite.Added.status : Strings.Search.Favorite.Add.action,
                label: favorite.isOn
                    ? Strings.Search.Favorite.Remove.label(title: hit.title)
                    : Strings.Search.Favorite.Add.label(title: hit.title),
                isOn: favorite.isOn,
                isEnabled: hit.favoriteKey != nil && !favorite.isBusy,
                isWorking: favorite.isBusy),
            error: marks.error
        )
    }
}
