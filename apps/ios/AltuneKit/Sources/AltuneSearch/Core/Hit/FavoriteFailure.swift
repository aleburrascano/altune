import AltuneShared
import AltuneStrings

extension Hit {
    package func favoriteFailure(_ failure: RequestFailure, adding: Bool) -> String? {
        FailureMessage.text(failure) { reason in
            adding
                ? Strings.Search.Favorite.Item.failed(title: title, reason: reason)
                : Strings.Search.Favorite.Remove.failed(title: title, reason: reason)
        }
    }
}

extension FavoriteAddOutcome {
    package var isFull: Bool {
        self == .full
    }

    package var message: String? {
        isFull ? Strings.Search.Favorite.Full.failed : nil
    }
}
