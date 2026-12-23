import AltuneShared
import AltuneStrings

extension Hit {
    func favoriteAddFailure(_ failure: RequestFailure) -> String? {
        FailureMessage.text(failure) { reason in
            Strings.Search.Favorite.Item.failed(title: title, reason: reason)
        }
    }

    func favoriteRemoveFailure(_ failure: RequestFailure) -> String? {
        FailureMessage.text(failure) { reason in
            Strings.Search.Favorite.Remove.failed(title: title, reason: reason)
        }
    }
}

extension Hit {
    package func favoriteMessage(removed failure: RequestFailure?) -> String? {
        failure.flatMap { favoriteRemoveFailure($0) }
    }

    package func favoriteMessage(added answer: FavoriteAdded) -> String? {
        switch answer {
        case .success(let outcome): outcome.message
        case .failure(let failure): favoriteAddFailure(failure)
        }
    }
}
