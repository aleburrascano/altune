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

package typealias FavoriteAdded = Result<FavoriteAddOutcome, RequestFailure>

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

package enum FavoriteAddOutcome: Equatable, Sendable {
    case added
    case full
}

extension FavoriteAddOutcome {
    var keepsEntry: Bool {
        switch self {
        case .added:
            return true
        case .full:
            return false
        }
    }

    var isFull: Bool {
        self == .full
    }

    var message: String? {
        isFull ? Strings.Search.Favorite.Full.failed : nil
    }
}
