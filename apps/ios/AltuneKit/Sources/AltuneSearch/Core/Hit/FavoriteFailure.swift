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

package typealias FavoriteAdded = Result<FavoriteAddOutcome, RequestFailure>

extension Hit {
    package func favoriteMessage(removed failure: RequestFailure?) -> String? {
        failure.flatMap { favoriteFailure($0, adding: false) }
    }

    package func favoriteMessage(added answer: FavoriteAdded) -> String? {
        switch answer {
        case .success(let outcome): outcome.message
        case .failure(let failure): favoriteFailure(failure, adding: true)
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
