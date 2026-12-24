import AltuneShared
import AltuneStrings

package enum TopMatchOutcome: Equatable, Sendable {
    case searching
    case found(DetailTarget)
    case noMatch(String)
    case failed(String)
    case cancelled

    package init(page: SearchPage, name: String, isCancelled: Bool = false) {
        guard !isCancelled else {
            self = .cancelled
            return
        }
        guard let hit = page.results.first,
            let target = DetailTarget(hit: hit, searchID: page.searchID)
        else {
            self = .noMatch(Strings.Search.TopMatch.NoMatch.empty(name: name))
            return
        }
        self = .found(target)
    }

    package init(failure: RequestFailure, name: String) {
        self =
            failure == .cancelled
            ? .cancelled
            : .failed(Strings.Search.TopMatch.failed(name: name, reason: failure.reason))
    }

    package static func notSearchable(_ name: String) -> TopMatchOutcome {
        .noMatch(Strings.Search.TopMatch.NoMatch.empty(name: SearchQuery.committable(name)))
    }

    package var isSearching: Bool {
        self == .searching
    }

    package var match: DetailTarget? {
        guard case .found(let target) = self else { return nil }
        return target
    }

    package var failure: String? {
        guard case .failed(let message) = self else { return nil }
        return message
    }

    package var missing: String? {
        guard case .noMatch(let message) = self else { return nil }
        return message
    }
}

extension TopMatchOutcome: SkippedRead {
    static var skipped: TopMatchOutcome {
        .cancelled
    }
}
