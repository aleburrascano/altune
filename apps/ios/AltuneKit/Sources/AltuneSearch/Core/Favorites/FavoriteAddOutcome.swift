import AltuneShared
import AltuneStrings

package typealias FavoriteAdded = Result<FavoriteAddOutcome, RequestFailure>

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
