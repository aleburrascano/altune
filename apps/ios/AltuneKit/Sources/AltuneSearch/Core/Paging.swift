import AltuneShared
import AltuneStrings

package struct NextPage: Equatable, Sendable {
    public let offset: Int
    public let searchID: String?

    package static let pageSize = 20
    package static let maximumPages = 25
    package static let maximumOffset = 200

    public static func after(_ pages: [SearchPage]) -> NextPage? {
        guard let last = pages.last, last.hasMore, pages.count < maximumPages,
            !last.results.isEmpty
        else { return nil }
        let offset = last.offset + last.results.count
        guard offset <= maximumOffset else { return nil }
        return NextPage(offset: offset, searchID: last.searchID)
    }

    package static func firstRequest(query: String) -> SearchRequest {
        SearchRequest(query: query, limit: pageSize)
    }

    public func request(query: String) -> SearchRequest {
        SearchRequest(query: query, offset: offset, limit: Self.pageSize, searchID: searchID)
    }
}

public enum ListView: Equatable, Sendable {
    case loading
    case error(String)
    case pending
    case failed
    case empty
    case items([Hit])
}

extension Load where Value == HitList {
    package var listView: ListView {
        switch self {
        case .loading:
            return .loading
        case .failed(let failure):
            return .error(Strings.Search.Load.failed(reason: failure.reason))
        case .loaded(let list):
            guard list.items.isEmpty else { return .items(list.items) }
            switch list.outcome {
            case .pending:
                return .pending
            case .failed:
                return .failed
            case .answered:
                return .empty
            }
        }
    }
}
